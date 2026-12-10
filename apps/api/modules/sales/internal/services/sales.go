package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/units"
	catc "pos/api/modules/catalog/contract"
	iamc "pos/api/modules/iam/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
	"pos/posengine"
)

func (s *Service) ingestSale(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	if dup, err := exists(ctx, s.repo.Sales.C, rec.ID); err != nil || dup {
		return result(rec, contract.Duplicate, ""), err
	}
	var in dto.Sale
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	c := newCheck(src, rec.Type, rec.ID, in.Number)
	sale, err := s.verifySale(ctx, c, rec.ID, &in)
	if err != nil {
		return contract.Result{}, err
	}
	sale.ExceptionCode = c.codes()

	err = s.db.Tx(ctx, func(ctx context.Context) error {
		ok, err := insertOnce(ctx, s.repo.Sales, sale)
		if err != nil {
			return err
		}
		if !ok {
			return errDuplicate
		}
		if err := s.saveChecks(ctx, c); err != nil {
			return err
		}
		return s.bus.Publish(ctx, contract.EventSaleCompleted, contract.SaleCompleted{SaleID: sale.ID, Number: sale.Number,
			BranchID: src.BranchID, Lines: stockLines(sale.Lines, nil), Account: account(sale.Customer, charged(sale.Payments), sale.At)})
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

// stockLines totals quantity per product; qty(i) overrides each line's quantity when given.
func stockLines(lines []models.SaleLine, qty func(i int) int64) []contract.StockLine {
	var out []contract.StockLine
	idx := map[string]int{}
	for i, l := range lines {
		q := l.Qty
		if qty != nil {
			q = qty(i)
		}
		if q <= 0 {
			continue
		}
		if j, ok := idx[l.ProductID]; ok {
			out[j].Qty += q
			continue
		}
		idx[l.ProductID] = len(out)
		out = append(out, contract.StockLine{ProductID: l.ProductID, Qty: q})
	}
	return out
}

// reference is the server's view of the data a sale was rung up with, at the sale time.
type reference struct {
	company   orgc.Company
	products  map[string]catc.Product
	prices    map[string]int64
	promos    []posengine.Promo
	rates     map[string]int64
	discounts map[string]orgc.DiscountType
	methods   map[string]orgc.PaymentMethod
	users     map[string]iamc.User
}

func (s *Service) reference(ctx context.Context, branch string, in *dto.Sale) (reference, error) {
	var ref reference
	var err error
	if ref.company, err = s.org.Company(ctx); err != nil {
		return ref, err
	}
	ids := []string{}
	userIDs := []string{in.CashierID}
	for _, l := range in.Lines {
		if _, err := bson.ObjectIDFromHex(l.ProductID); err == nil {
			ids = append(ids, l.ProductID)
		}
		userIDs = append(userIDs, l.OverrideApprovedBy)
		for _, d := range l.Discounts {
			userIDs = append(userIDs, d.ApprovedBy)
		}
	}
	for _, d := range in.Discounts {
		userIDs = append(userIDs, d.ApprovedBy)
	}
	ps, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return ref, err
	}
	ref.products = map[string]catc.Product{}
	for _, p := range ps {
		ref.products[p.ID] = p
	}
	if ref.prices, err = s.catalog.PricesAt(ctx, branch, ids, in.At); err != nil {
		return ref, err
	}
	promos, err := s.catalog.PromosAt(ctx, branch, in.At)
	if err != nil {
		return ref, err
	}
	for _, p := range promos {
		ref.promos = append(ref.promos, posengine.Promo{ID: p.ID, Method: p.Method, Value: p.Value, ProductIDs: p.ProductIDs, CategoryIDs: p.CategoryIDs})
	}
	rates, err := s.org.TaxRates(ctx)
	if err != nil {
		return ref, err
	}
	ref.rates = map[string]int64{}
	for _, r := range rates {
		ref.rates[r.ID] = r.RateBP
	}
	ds, err := s.org.DiscountTypes(ctx)
	if err != nil {
		return ref, err
	}
	ref.discounts = map[string]orgc.DiscountType{}
	for _, d := range ds {
		ref.discounts[d.ID] = d
	}
	ms, err := s.org.PaymentMethods(ctx)
	if err != nil {
		return ref, err
	}
	ref.methods = map[string]orgc.PaymentMethod{}
	for _, m := range ms {
		ref.methods[m.ID] = m
	}
	ref.users, err = s.people(ctx, userIDs...)
	return ref, err
}

// discounts resolves the discounts used against their types, checking scope, reference and approval.
// It returns the server's definition of each (what the sale is re-computed with) and what to store.
func (c *check) discounts(ref reference, where, scope string, uses []dto.DiscountUse, cashier models.Person, amount int64) ([]posengine.Discount, []models.AppliedDiscount) {
	engine := make([]posengine.Discount, len(uses))
	stored := make([]models.AppliedDiscount, len(uses))
	for i, u := range uses {
		engine[i] = posengine.Discount{TypeID: u.TypeID, Method: u.Method, Value: u.Value, TaxExempt: u.TaxExempt}
		stored[i] = models.AppliedDiscount{TypeID: u.TypeID, Name: "Unknown discount", Method: u.Method, Value: u.Value, TaxExempt: u.TaxExempt, Reference: u.Reference}
		t, ok := ref.discounts[u.TypeID]
		if !ok {
			c.flag(ExDiscountMismatch, "A discount on the sale doesn't match the discount types on the server.", fmt.Sprintf("%s: unknown discount type %s", where, u.TypeID))
			continue
		}
		stored[i].Name = t.Name
		engine[i] = posengine.Discount{TypeID: t.ID, Method: t.Method, Value: t.Value, TaxExempt: t.TaxExempt}
		switch {
		case t.Method != u.Method || t.Value != u.Value || t.TaxExempt != u.TaxExempt:
			c.flag(ExDiscountMismatch, "A discount on the sale doesn't match the discount types on the server.", fmt.Sprintf("%s: %s was applied with different settings than the server has", where, t.Name))
		case t.Scope != scope:
			c.flag(ExDiscountMismatch, "A discount on the sale doesn't match the discount types on the server.", fmt.Sprintf("%s: %s is a %s discount", where, t.Name, t.Scope))
		case t.RequiresReference && u.Reference == "":
			c.flag(ExDiscountMismatch, "A discount on the sale doesn't match the discount types on the server.", fmt.Sprintf("%s: %s needs a reference", where, t.Name))
		}
		if t.RequiresApproval || u.ApprovedBy != "" {
			if u.ApprovedBy == "" {
				c.flag(ExUnauthorizedApproval, "A user acted without the permission for it.", fmt.Sprintf("%s: %s needs a manager's approval", where, t.Name))
				continue
			}
			p := c.person(ref.users, u.ApprovedBy, where+" discount approver", PermDiscount)
			stored[i].ApprovedBy = &p
			c.approve(models.ApproveDiscount, p, cashier, amount, t.Name)
		}
	}
	return engine, stored
}

// verifySale builds the stored sale from what the register charged and re-computes it from
// server data at the sale time, flagging every difference.
func (s *Service) verifySale(ctx context.Context, c *check, id string, in *dto.Sale) (models.Sale, error) {
	ref, err := s.reference(ctx, c.src.BranchID, in)
	if err != nil {
		return models.Sale{}, err
	}
	cashier := c.person(ref.users, in.CashierID, "cashier", PermSell)
	sale := models.Sale{ID: id, Number: in.Number, BranchID: c.branch, RegisterID: c.register, DeviceID: c.src.DeviceID,
		ShiftID: in.ShiftID, Cashier: cashier, At: in.At.UTC(), ReceivedAt: c.src.ReceivedAt, RoundingStep: in.RoundingStep,
		Subtotal: in.Totals.Subtotal, Exempted: in.Totals.Exempted, Discount: in.Totals.Discount, Tax: in.Totals.Tax,
		Rounding: in.Totals.Rounding, Total: in.Totals.Total, Change: in.Change, Status: models.StatusCompleted, UpdatedAt: c.src.ReceivedAt}
	if in.Customer != nil {
		sale.Customer = &models.Customer{ID: in.Customer.ID, Name: in.Customer.Name, TaxID: in.Customer.TaxID, Address: in.Customer.Address}
	}

	input := posengine.Input{TaxInclusive: ref.company.TaxInclusive, Promos: ref.promos, Rounding: in.RoundingStep}
	explained := false // a specific exception already explains a different total
	for i, l := range in.Lines {
		where := fmt.Sprintf("Line %d (%s)", i+1, l.SKU)
		line := models.SaleLine{ProductID: l.ProductID, SKU: l.SKU, Name: l.Name, Unit: l.Unit, CategoryID: l.CategoryID, Qty: l.Qty,
			Price: l.Price, Override: l.Override, OverrideReason: l.OverrideReason, TaxRateBP: l.TaxRateBP,
			UnitPrice: l.Result.UnitPrice, PromoID: l.Result.PromoID, Gross: l.Result.Gross, Exempted: l.Result.Exempted,
			LineDiscount: l.Result.LineDiscount, OrderDiscount: l.Result.OrderDiscount, TaxExempt: l.Result.TaxExempt,
			Tax: l.Result.Tax, Net: l.Result.Net, Total: l.Result.Total}
		el := posengine.Line{ProductID: l.ProductID, CategoryID: l.CategoryID, Qty: l.Qty, Price: l.Price, Override: l.Override, TaxRateBP: l.TaxRateBP}
		if p, ok := ref.products[l.ProductID]; ok {
			el.CategoryID, el.Price, el.TaxRateBP = p.CategoryID, ref.prices[p.ID], ref.rates[p.TaxRateID]
			if l.Price != el.Price {
				explained = true
				c.flag(ExPriceMismatch, "The register charged a different price than the server had at the time of sale.",
					fmt.Sprintf("%s: register %s, server %s", where, units.FormatMoney(l.Price), units.FormatMoney(el.Price)))
			}
			if l.TaxRateBP != el.TaxRateBP {
				explained = true
				c.flag(ExTaxMismatch, "The register used a different tax rate than the server has.",
					fmt.Sprintf("%s: register %s%%, server %s%%", where, units.FormatMoney(l.TaxRateBP), units.FormatMoney(el.TaxRateBP)))
			}
			if !p.Active {
				c.flag(ExUnknownProduct, "The sale has products that are archived or unknown on the server.", fmt.Sprintf("%s: %s is archived", where, p.Name))
			}
		} else {
			explained = true
			c.flag(ExUnknownProduct, "The sale has products that are archived or unknown on the server.", fmt.Sprintf("%s: product %s not found", where, l.ProductID))
		}
		if l.Override != nil {
			actor, role := in.CashierID, where+" price override by cashier"
			if l.OverrideApprovedBy != "" {
				actor, role = l.OverrideApprovedBy, where+" price override approver"
			}
			p := c.person(ref.users, actor, role, PermOverride)
			line.OverrideBy = &p
			if l.OverrideApprovedBy != "" {
				c.approve(models.ApprovePriceOverride, p, cashier, posengine.Value(l.Qty, l.Price-*l.Override),
					fmt.Sprintf("%s from %s to %s: %s", l.Name, units.FormatMoney(l.Price), units.FormatMoney(*l.Override), l.OverrideReason))
			}
		}
		nBefore := len(c.list)
		el.Discounts, line.Discounts = c.discounts(ref, where, "line", l.Discounts, cashier, l.Result.LineDiscount)
		explained = explained || len(c.list) > nBefore
		input.Lines = append(input.Lines, el)
		sale.Lines = append(sale.Lines, line)
	}
	var orderDiscount int64
	for _, l := range in.Lines {
		orderDiscount += l.Result.OrderDiscount
	}
	nBefore := len(c.list)
	input.Discounts, sale.Discounts = c.discounts(ref, "Order", "order", in.Discounts, cashier, orderDiscount)
	explained = explained || len(c.list) > nBefore

	want, err := posengine.Compute(input)
	if err != nil {
		c.flag(ExTotalMismatch, "The server couldn't re-compute the sale.", err.Error())
	} else if !explained {
		for i, l := range in.Lines {
			if l.Result != want.Lines[i] {
				c.flag(ExTotalMismatch, "The server's re-computation of the sale differs from what the register charged.",
					fmt.Sprintf("Line %d (%s): register total %s, server %s", i+1, l.SKU, units.FormatMoney(l.Result.Total), units.FormatMoney(want.Lines[i].Total)))
			}
		}
		got := dto.Totals{Subtotal: want.Subtotal, Exempted: want.Exempted, Discount: want.Discount, Tax: want.Tax, Rounding: want.Rounding, Total: want.Total}
		if got != in.Totals {
			c.flag(ExTotalMismatch, "The server's re-computation of the sale differs from what the register charged.",
				fmt.Sprintf("Sale total: register %s, server %s", units.FormatMoney(in.Totals.Total), units.FormatMoney(want.Total)))
		}
	}

	tender := make([]posengine.Payment, len(in.Payments))
	for i, p := range in.Payments {
		pay := models.Payment{MethodID: p.MethodID, Name: "Unknown method", Amount: p.Amount, Reference: p.Reference}
		if m, ok := ref.methods[p.MethodID]; ok {
			pay.Name, pay.Kind = m.Name, m.Kind
			if !m.AvailableIn(c.src.BranchID) {
				c.flag(ExPaymentMismatch, "The payments on the sale don't check out.", fmt.Sprintf("%s isn't available in this branch", m.Name))
			}
			if m.RequiresReference && p.Reference == "" {
				c.flag(ExPaymentMismatch, "The payments on the sale don't check out.", fmt.Sprintf("%s payment has no reference number", m.Name))
			}
		} else {
			c.flag(ExPaymentMismatch, "The payments on the sale don't check out.", fmt.Sprintf("unknown payment method %s", p.MethodID))
		}
		tender[i] = posengine.Payment{Amount: p.Amount, Cash: pay.Kind == orgc.PaymentKindCash}
		sale.Payments = append(sale.Payments, pay)
	}
	if charged(sale.Payments) > 0 && (sale.Customer == nil || sale.Customer.ID == "") {
		c.flag(ExPaymentMismatch, "The payments on the sale don't check out.", "charged to an account, but no customer account was chosen")
	}
	if change, err := posengine.Tender(in.Totals.Total, tender); err != nil {
		c.flag(ExPaymentMismatch, "The payments on the sale don't check out.", err.Error())
	} else if change != in.Change {
		c.flag(ExPaymentMismatch, "The payments on the sale don't check out.",
			fmt.Sprintf("change given %s, expected %s", units.FormatMoney(in.Change), units.FormatMoney(change)))
	}

	if in.At.After(c.src.ReceivedAt.Add(ClockSkew)) {
		c.flag(ExClockSkew, "The register's clock is ahead of the server's.", fmt.Sprintf("sale time %s, received %s",
			in.At.UTC().Format("2006-01-02 15:04:05"), c.src.ReceivedAt.Format("2006-01-02 15:04:05")+" UTC"))
	}
	if n, err := s.repo.Sales.C.CountDocuments(ctx, bson.M{"register_id": c.register, "number": in.Number, "_id": bson.M{"$ne": id}}); err != nil {
		return sale, err
	} else if n > 0 {
		c.flag(ExDuplicateNumber, "Another sale from this register already has this receipt number.", in.Number)
	}
	return sale, nil
}

// charged is the part of the payments put on a customer account.
func charged(payments []models.Payment) int64 {
	var n int64
	for _, p := range payments {
		if p.Kind == orgc.PaymentKindAccount {
			n += p.Amount
		}
	}
	return n
}

// account is what a sale, void or return does to a customer account; nothing without a customer.
func account(c *models.Customer, amount int64, at time.Time) contract.Account {
	if c == nil || c.ID == "" || amount == 0 {
		return contract.Account{At: at}
	}
	return contract.Account{CustomerID: c.ID, Amount: amount, At: at}
}
