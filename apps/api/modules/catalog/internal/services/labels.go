package services

import (
	"context"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/code"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/border"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/units"
	"pos/api/modules/catalog/internal/dto"
	"pos/api/modules/catalog/internal/models"
)

const (
	maxLabels     = 3000
	labelsPerRow  = 3
	labelHeightMM = 30
)

// Labels renders an A4 sheet of shelf/barcode labels (name, branch price, barcode or SKU).
func (s *Service) Labels(ctx context.Context, in dto.LabelRequest) ([]byte, error) {
	branchID, _ := bson.ObjectIDFromHex(auth.BranchFrom(ctx))
	ids := make([]bson.ObjectID, len(in.Items))
	total := 0
	for i, it := range in.Items {
		ids[i], _ = bson.ObjectIDFromHex(it.ProductID)
		total += it.Copies
	}
	if total > maxLabels {
		return nil, apperror.Field("items", "At most 3,000 labels per sheet.")
	}
	ps, err := s.repo.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := map[bson.ObjectID]models.Product{}
	for _, p := range ps {
		byID[p.ID] = p
	}
	company, err := s.org.Company(ctx)
	if err != nil {
		return nil, err
	}

	m := maroto.New(config.NewBuilder().WithLeftMargin(8).WithRightMargin(8).WithTopMargin(10).
		WithMaxGridSize(labelsPerRow).WithTitle("Labels", true).Build())
	var cols []core.Col
	flush := func() {
		for len(cols) < labelsPerRow {
			cols = append(cols, col.New(1))
		}
		m.AddRows(row.New(labelHeightMM).Add(cols...))
		cols = nil
	}
	for i, it := range in.Items {
		p, ok := byID[ids[i]]
		if !ok {
			return nil, apperror.Field("items", "Unknown product.")
		}
		value := p.SKU
		if len(p.Barcodes) > 0 {
			value = p.Barcodes[0]
		}
		for range it.Copies {
			cols = append(cols, label(p, value, company.Currency+" "+units.FormatMoney(p.PriceAt(branchID))))
			if len(cols) == labelsPerRow {
				flush()
			}
		}
	}
	if len(cols) > 0 {
		flush()
	}
	doc, err := m.Generate()
	if err != nil {
		return nil, err
	}
	return doc.GetBytes(), s.audit.Record(ctx, "catalog.labels.print", "product", "", nil, map[string]int{"labels": total})
}

func label(p models.Product, barcode, price string) core.Col {
	return col.New(1).Add(
		text.New(p.Name, props.Text{Top: 2, Left: 2, Right: 2, Size: 8, Style: fontstyle.Bold}),
		text.New(price, props.Text{Top: 9, Left: 2, Right: 2, Size: 12, Style: fontstyle.Bold}),
		code.NewBar(barcode, props.Barcode{Top: 16, Left: 2, Percent: 60, Proportion: props.Proportion{Width: 20, Height: 4}}),
		text.New(barcode, props.Text{Top: 25, Size: 7, Align: align.Center}),
	).WithStyle(&props.Cell{BorderType: border.Full, BorderColor: &props.Color{Red: 203, Green: 208, Blue: 216}, BorderThickness: 0.1})
}
