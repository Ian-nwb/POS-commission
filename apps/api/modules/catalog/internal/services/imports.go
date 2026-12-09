package services

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/csvin"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/units"
	"pos/api/modules/catalog/internal/dto"
	"pos/api/modules/catalog/internal/models"
)

const maxImportRows = 5000

// ImportProducts creates or updates products by SKU from a CSV whose columns match the export.
// Optional columns that are present overwrite the value (blank clears it); absent columns keep it.
// Nothing is saved if any row has an error.
func (s *Service) ImportProducts(ctx context.Context, r io.Reader) (dto.ImportResult, error) {
	res := dto.ImportResult{Errors: []dto.RowError{}}
	rows, err := csvin.Read(r, maxImportRows, "sku", "name")
	if err != nil {
		return res, apperror.Field("file", err.Error())
	}
	skus := make([]string, len(rows))
	for i, row := range rows {
		skus[i] = normalizeSKU(row.Get("sku"))
	}
	existing, err := s.repo.Products.All(ctx, bson.M{"sku": bson.M{"$in": skus}}, nil)
	if err != nil {
		return res, err
	}
	bySKU := map[string]models.Product{}
	for _, p := range existing {
		bySKU[p.SKU] = p
	}
	cats, err := s.Categories(ctx)
	if err != nil {
		return res, err
	}
	catByName := map[string]*bson.ObjectID{}
	for _, c := range cats {
		catByName[strings.ToLower(c.Name)] = &c.ID
	}
	rates, err := s.org.TaxRates(ctx)
	if err != nil {
		return res, err
	}
	var defaultTax *bson.ObjectID
	rateByName := map[string]*bson.ObjectID{}
	for _, r := range rates {
		id, _ := bson.ObjectIDFromHex(r.ID)
		rateByName[strings.ToLower(r.Name)] = &id
		if r.IsDefault && r.Active {
			defaultTax = &id
		}
	}

	t := now()
	var newCats []models.Category
	var creates, updates []models.Product
	var befores []*models.Product
	seenSKU, seenBarcode := map[string]int{}, map[string]string{}
	fail := func(line int, format string, a ...any) {
		if len(res.Errors) < 100 {
			res.Errors = append(res.Errors, dto.RowError{Line: line, Message: fmt.Sprintf(format, a...)})
		}
	}
	has := func(row csvin.Row, col string) bool { _, ok := row.Values[col]; return ok }

	for i, row := range rows {
		sku, name := skus[i], row.Get("name")
		switch {
		case sku == "" || len(sku) > 40:
			fail(row.Line, "SKU is required (at most 40 characters).")
			continue
		case seenSKU[sku] > 0:
			fail(row.Line, "SKU %s also appears on line %d.", sku, seenSKU[sku])
			continue
		case name == "" || len(name) > 160:
			fail(row.Line, "Name is required (at most 160 characters).")
			continue
		}
		seenSKU[sku] = row.Line
		cur, exists := bySKU[sku]
		p := cur
		if !exists {
			p = models.Product{ID: bson.NewObjectID(), SKU: sku, Unit: "pc", TrackStock: true, Status: models.StatusActive,
				TaxRateID: defaultTax, BranchPrices: []models.BranchPrice{}, CreatedAt: t}
		}
		p.Name, p.UpdatedAt = name, t
		if has(row, "unit") && row.Get("unit") != "" {
			u := strings.ToLower(row.Get("unit"))
			if !slices.Contains(models.Units, u) {
				fail(row.Line, "Unit %q is not one of %s.", row.Get("unit"), strings.Join(models.Units, ", "))
				continue
			}
			p.Unit = u
		}
		if has(row, "price") {
			v, err := units.ParseMoney(row.Get("price"))
			if err != nil || v < 0 {
				fail(row.Line, "Price %q is not a valid amount.", row.Get("price"))
				continue
			}
			p.Price = v
		}
		if has(row, "category") {
			p.CategoryID = nil
			if n := row.Get("category"); n != "" {
				id, ok := catByName[strings.ToLower(n)]
				if !ok {
					c := models.Category{ID: bson.NewObjectID(), Name: n, Active: true, CreatedAt: t, UpdatedAt: t}
					newCats = append(newCats, c)
					id = &c.ID
					catByName[strings.ToLower(n)] = id
				}
				p.CategoryID = id
			}
		}
		if has(row, "tax") {
			switch n := strings.ToLower(row.Get("tax")); n {
			case "", "none":
				p.TaxRateID = nil
			default:
				id, ok := rateByName[n]
				if !ok {
					fail(row.Line, "Tax rate %q doesn't exist. Use a name from Settings, Tax rates, or None.", row.Get("tax"))
					continue
				}
				p.TaxRateID = id
			}
		}
		if has(row, "barcodes") {
			p.Barcodes = normalizeBarcodes(strings.FieldsFunc(row.Get("barcodes"), func(r rune) bool { return strings.ContainsRune(" ,;|", r) }))
		}
		dup := false
		for _, b := range p.Barcodes {
			if other, ok := seenBarcode[b]; ok {
				fail(row.Line, "Barcode %s is also used by SKU %s in this file.", b, other)
				dup = true
			}
			seenBarcode[b] = sku
		}
		if dup {
			continue
		}
		if has(row, "track_stock") {
			switch strings.ToLower(row.Get("track_stock")) {
			case "yes", "y", "true", "1":
				p.TrackStock = true
			case "no", "n", "false", "0":
				p.TrackStock = false
			default:
				fail(row.Line, "Track stock must be Yes or No.")
				continue
			}
		}
		if has(row, "status") && row.Get("status") != "" {
			st := strings.ToLower(row.Get("status"))
			if st != models.StatusActive && st != models.StatusArchived {
				fail(row.Line, "Status must be active or archived.")
				continue
			}
			p.Status = st
		}
		if exists {
			c := cur
			befores = append(befores, &c)
			updates = append(updates, p)
		} else {
			creates = append(creates, p)
		}
	}

	// Barcodes already used by products outside this file.
	if len(seenBarcode) > 0 {
		codes := make([]string, 0, len(seenBarcode))
		for b := range seenBarcode {
			codes = append(codes, b)
		}
		clash, err := s.repo.Products.All(ctx, bson.M{"barcodes": bson.M{"$in": codes}, "sku": bson.M{"$nin": skus}}, nil)
		if err != nil {
			return res, err
		}
		for _, other := range clash {
			for _, b := range other.Barcodes {
				if sku, ok := seenBarcode[b]; ok {
					fail(seenSKU[sku], "Barcode %s is already used by %s (%s).", b, other.Name, other.SKU)
				}
			}
		}
	}
	if len(res.Errors) > 0 {
		return res, nil
	}

	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if len(newCats) > 0 {
			docs := make([]any, len(newCats))
			for i, c := range newCats {
				docs[i] = c
			}
			if _, err := s.repo.Categories.C.InsertMany(ctx, docs); err != nil {
				return err
			}
		}
		for _, p := range creates {
			if err := s.repo.Products.Insert(ctx, p); err != nil {
				return err
			}
			if err := s.recordPriceChanges(ctx, nil, p, t); err != nil {
				return err
			}
		}
		for i, p := range updates {
			if err := s.repo.Products.Replace(ctx, p.ID, p); err != nil {
				return err
			}
			if err := s.recordPriceChanges(ctx, befores[i], p, t); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, "catalog.product.import", "product", "", nil,
			map[string]int{"created": len(creates), "updated": len(updates), "categories_created": len(newCats)})
	})
	if err != nil {
		return res, productWriteError(err)
	}
	res.Created, res.Updated = len(creates), len(updates)
	return res, nil
}

// ProductsTable is the product export; its columns are the import columns, so an export can be edited and re-imported.
func (s *Service) ProductsTable(ctx context.Context, q string, query dto.ProductQuery) (export.Table, error) {
	f, err := productFilter(q, query.CategoryID, query.Status)
	if err != nil {
		return export.Table{}, err
	}
	ps, err := s.repo.Products.All(ctx, f, byName)
	if err != nil {
		return export.Table{}, err
	}
	cats, err := s.Categories(ctx)
	if err != nil {
		return export.Table{}, err
	}
	catName := map[bson.ObjectID]string{}
	for _, c := range cats {
		catName[c.ID] = c.Name
	}
	rates, err := s.org.TaxRates(ctx)
	if err != nil {
		return export.Table{}, err
	}
	rateName := map[string]string{}
	for _, r := range rates {
		rateName[r.ID] = r.Name
	}
	t, err := s.table(ctx, "Products")
	if err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Name", Width: 4}, {Header: "Category", Width: 2},
		{Header: "Unit"}, {Header: "Price", Width: 2, Right: true}, {Header: "Barcodes", Width: 3}, {Header: "Tax", Width: 2},
		{Header: "Track stock"}, {Header: "Status"}}
	for _, p := range ps {
		cat, tax, track := "", "None", "No"
		if p.CategoryID != nil {
			cat = catName[*p.CategoryID]
		}
		if p.TaxRateID != nil {
			tax = rateName[p.TaxRateID.Hex()]
		}
		if p.TrackStock {
			track = "Yes"
		}
		t.Rows = append(t.Rows, []string{p.SKU, p.Name, cat, p.Unit, units.FormatMoney(p.Price), strings.Join(p.Barcodes, " "), tax, track, p.Status})
	}
	return t, s.audit.Record(ctx, "catalog.product.export", "product", "", nil, map[string]int{"rows": len(t.Rows)})
}

// table starts an export table with the company header filled in.
func (s *Service) table(ctx context.Context, title string) (export.Table, error) {
	c, err := s.org.Company(ctx)
	p, _ := auth.FromContext(ctx)
	return export.Table{Title: title, Company: c.Name, Timezone: c.Timezone, GeneratedBy: p.Name}, err
}
