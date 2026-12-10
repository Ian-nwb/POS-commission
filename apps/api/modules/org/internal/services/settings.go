package services

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/modules/org/internal/dto"
	"pos/api/modules/org/internal/models"
)

// ---- Payment methods ----

func (s *Service) PaymentMethods(ctx context.Context) ([]models.PaymentMethod, error) {
	return s.repo.PaymentMethods.All(ctx, bson.M{}, bson.D{{Key: "sort_order", Value: 1}, {Key: "name", Value: 1}})
}

func (s *Service) SavePaymentMethod(ctx context.Context, id *bson.ObjectID, in dto.PaymentMethod) (models.PaymentMethod, error) {
	branchIDs, err := database.IDs(in.BranchIDs)
	if err != nil {
		return models.PaymentMethod{}, apperror.Field("branch_ids", err.Error())
	}
	t := now()
	var before *models.PaymentMethod
	m := models.PaymentMethod{ID: bson.NewObjectID(), Kind: models.PaymentKindOther, CreatedAt: t}
	if in.Kind == models.PaymentKindAccount {
		m.Kind = models.PaymentKindAccount
	}
	if id != nil {
		cur, err := s.repo.PaymentMethods.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return m, apperror.NotFound("Payment method")
		}
		if err != nil {
			return m, err
		}
		if cur.System && !in.Active {
			return cur, apperror.Field("active", "Cash is built in and can't be turned off.")
		}
		before, m = &cur, cur
	}
	m.Name, m.RequiresReference, m.BranchIDs, m.SortOrder, m.Active = in.Name, in.RequiresReference, branchIDs, in.SortOrder, in.Active
	m.UpdatedAt = t
	if m.System {
		m.RequiresReference = false
	}
	return m, s.save(ctx, "payment_method", id, before, m, func(ctx context.Context) error {
		if id == nil {
			return s.repo.PaymentMethods.Insert(ctx, m)
		}
		return s.repo.PaymentMethods.Replace(ctx, m.ID, m)
	})
}

// ---- Tax rates ----

func (s *Service) TaxRates(ctx context.Context) ([]models.TaxRate, error) {
	return s.repo.TaxRates.All(ctx, bson.M{}, bson.D{{Key: "name", Value: 1}})
}

func (s *Service) SaveTaxRate(ctx context.Context, id *bson.ObjectID, in dto.TaxRate) (models.TaxRate, error) {
	t := now()
	var before *models.TaxRate
	r := models.TaxRate{ID: bson.NewObjectID(), CreatedAt: t}
	if id != nil {
		cur, err := s.repo.TaxRates.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return r, apperror.NotFound("Tax rate")
		}
		if err != nil {
			return r, err
		}
		before, r = &cur, cur
	}
	if in.IsDefault && !in.Active {
		return r, apperror.Field("is_default", "The default tax rate must be active.")
	}
	r.Name, r.RateBP, r.IsDefault, r.Active, r.UpdatedAt = in.Name, in.RateBP, in.IsDefault, in.Active, t
	return r, s.save(ctx, "tax_rate", id, before, r, func(ctx context.Context) error {
		if r.IsDefault {
			if err := s.repo.ClearDefaultTax(ctx, r.ID); err != nil {
				return err
			}
		}
		if id == nil {
			return s.repo.TaxRates.Insert(ctx, r)
		}
		return s.repo.TaxRates.Replace(ctx, r.ID, r)
	})
}

// ---- Discount types ----

func (s *Service) DiscountTypes(ctx context.Context) ([]models.DiscountType, error) {
	return s.repo.DiscountTypes.All(ctx, bson.M{}, bson.D{{Key: "name", Value: 1}})
}

func (s *Service) SaveDiscountType(ctx context.Context, id *bson.ObjectID, in dto.DiscountType) (models.DiscountType, error) {
	if in.Method == "percent" && in.Value > 10000 {
		return models.DiscountType{}, apperror.Field("value", "A percentage can't be more than 100%.")
	}
	t := now()
	var before *models.DiscountType
	d := models.DiscountType{ID: bson.NewObjectID(), CreatedAt: t}
	if id != nil {
		cur, err := s.repo.DiscountTypes.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return d, apperror.NotFound("Discount type")
		}
		if err != nil {
			return d, err
		}
		before, d = &cur, cur
	}
	d.Name, d.Method, d.Value, d.Scope = in.Name, in.Method, in.Value, in.Scope
	d.RequiresReference, d.ReferenceLabel, d.RequiresApproval = in.RequiresReference, in.ReferenceLabel, in.RequiresApproval
	d.TaxExempt, d.Active, d.UpdatedAt = in.TaxExempt, in.Active, t
	if !d.RequiresReference {
		d.ReferenceLabel = ""
	}
	return d, s.save(ctx, "discount_type", id, before, d, func(ctx context.Context) error {
		if id == nil {
			return s.repo.DiscountTypes.Insert(ctx, d)
		}
		return s.repo.DiscountTypes.Replace(ctx, d.ID, d)
	})
}

// save runs write + audit in one transaction and maps duplicate names to a field error.
func (s *Service) save(ctx context.Context, entity string, id *bson.ObjectID, before, after any, write func(context.Context) error) error {
	action, entityID := "org."+entity+".create", ""
	if id != nil {
		action, entityID = "org."+entity+".update", id.Hex()
	}
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if err := write(ctx); err != nil {
			return err
		}
		return s.audit.Record(ctx, action, entity, entityID, before, after)
	})
	if database.IsDuplicate(err) {
		return apperror.Field("name", "This name is already used.")
	}
	return err
}

// ---- Exports ----

func (s *Service) BranchesTable(ctx context.Context) (export.Table, error) {
	bs, err := s.Branches(ctx, true)
	if err != nil {
		return export.Table{}, err
	}
	c, err := s.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	p, _ := auth.FromContext(ctx)
	t := export.Table{Title: "Branches", Company: c.Name, Timezone: c.Timezone, GeneratedBy: p.Name,
		Columns: []export.Column{{Header: "Code"}, {Header: "Name", Width: 3}, {Header: "Address", Width: 4}, {Header: "Phone", Width: 2}, {Header: "Timezone", Width: 2}, {Header: "Status"}}}
	for _, b := range bs {
		t.Rows = append(t.Rows, []string{b.Code, b.Name, b.Address, b.Phone, b.Timezone, b.Status})
	}
	return t, s.audit.Record(ctx, "org.branch.export", "branch", "", nil, map[string]int{"rows": len(t.Rows)})
}
