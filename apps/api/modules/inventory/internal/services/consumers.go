package services

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/modules/inventory/contract"
	"pos/api/modules/inventory/internal/models"
	salc "pos/api/modules/sales/contract"
)

const consumer = "inventory"

// Subscribe moves stock when registers sell, void and take returns. Each handler runs in the
// outbox's transaction, so stock moves exactly once per event.
func (s *Service) Subscribe(bus *events.Bus) {
	bus.Subscribe(salc.EventSaleCompleted, consumer, decode(s.saleCompleted))
	bus.Subscribe(salc.EventSaleVoided, consumer, decode(s.saleVoided))
	bus.Subscribe(salc.EventReturnProcessed, consumer, decode(s.returnProcessed))
}

func decode[T any](fn func(context.Context, T) error) events.Handler {
	return func(ctx context.Context, raw bson.Raw) error {
		var v T
		if err := bson.Unmarshal(raw, &v); err != nil {
			return err
		}
		return fn(ctx, v)
	}
}

// tracked keeps the lines whose product exists and tracks stock; others never move stock.
func (s *Service) tracked(ctx context.Context, lines []salc.StockLine) ([]salc.StockLine, error) {
	ids := make([]string, 0, len(lines))
	for _, l := range lines {
		if _, err := bson.ObjectIDFromHex(l.ProductID); err == nil {
			ids = append(ids, l.ProductID)
		}
	}
	ps, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return nil, err
	}
	track := map[string]bool{}
	for _, p := range ps {
		track[p.ID] = p.TrackStock
	}
	var out []salc.StockLine
	for _, l := range lines {
		if track[l.ProductID] && l.Qty > 0 {
			out = append(out, l)
		}
	}
	return out, nil
}

func (s *Service) saleCompleted(ctx context.Context, e salc.SaleCompleted) error {
	branch, err := bson.ObjectIDFromHex(e.BranchID)
	if err != nil {
		return err
	}
	lines, err := s.tracked(ctx, e.Lines)
	if err != nil {
		return err
	}
	moves := make([]move, len(lines))
	for i, l := range lines {
		pid, _ := bson.ObjectIDFromHex(l.ProductID)
		moves[i] = move{ProductID: pid, Qty: -l.Qty} // leaves at the current average cost
	}
	costs, err := s.post(ctx, branch, ref{Type: models.MoveSale, ID: e.SaleID, No: e.Number}, moves)
	if err != nil {
		return err
	}
	// Raised for every sale, tracked lines or not, so reporting can follow this event alone.
	ev := contract.SaleCosted{SaleID: e.SaleID, BranchID: e.BranchID, Costs: map[string]int64{}}
	for i, l := range lines {
		ev.Costs[l.ProductID] = costs[i]
	}
	return s.bus.Publish(ctx, contract.EventSaleCosted, ev)
}

// saleMoves returns the stock movements a sale made, so voids and returns use the cost it left at.
func (s *Service) saleMoves(ctx context.Context, saleID string) ([]models.Movement, error) {
	return s.repo.Ledger.All(ctx, bson.M{"ref_id": saleID, "type": models.MoveSale}, nil)
}

func (s *Service) saleVoided(ctx context.Context, e salc.SaleVoided) error {
	out, err := s.saleMoves(ctx, e.SaleID)
	if err != nil {
		return err
	}
	if len(out) == 0 {
		return nil // nothing tracked was sold
	}
	moves := make([]move, len(out))
	for i, m := range out {
		moves[i] = move{ProductID: m.ProductID, Qty: -m.Qty, Cost: &m.UnitCost}
	}
	_, err = s.post(ctx, out[0].BranchID, ref{Type: models.MoveVoid, ID: e.SaleID, No: e.Number, Note: "Voided sale"}, moves)
	return err
}

func (s *Service) returnProcessed(ctx context.Context, e salc.ReturnProcessed) error {
	branch, err := bson.ObjectIDFromHex(e.BranchID)
	if err != nil {
		return err
	}
	lines, err := s.tracked(ctx, e.Lines)
	if err != nil || len(lines) == 0 {
		return err
	}
	out, err := s.saleMoves(ctx, e.SaleID)
	if err != nil {
		return err
	}
	cost := map[bson.ObjectID]int64{}
	for _, m := range out {
		cost[m.ProductID] = m.UnitCost
	}
	moves := make([]move, len(lines))
	for i, l := range lines {
		pid, _ := bson.ObjectIDFromHex(l.ProductID)
		moves[i] = move{ProductID: pid, Qty: l.Qty}
		if c, ok := cost[pid]; ok {
			moves[i].Cost = &c // back at the cost it was sold at
		}
	}
	_, err = s.post(ctx, branch, ref{Type: models.MoveReturn, ID: e.ReturnID, No: e.Number, Note: "Sale " + e.SaleID}, moves)
	return err
}

func (s *Service) Reader() contract.Reader { return reader{s} }

type reader struct{ s *Service }

func (r reader) SaleCosts(ctx context.Context, saleIDs []string) (map[string]map[string]int64, error) {
	rows, err := r.s.repo.Ledger.All(ctx, bson.M{"ref_id": bson.M{"$in": saleIDs}, "type": models.MoveSale}, nil)
	out := map[string]map[string]int64{}
	for _, m := range rows {
		if out[m.RefID] == nil {
			out[m.RefID] = map[string]int64{}
		}
		out[m.RefID][m.ProductID.Hex()] = m.UnitCost
	}
	return out, err
}

func (r reader) StockSince(ctx context.Context, branchID string, after database.Key, limit int) ([]contract.Level, error) {
	b, err := bson.ObjectIDFromHex(branchID)
	if err != nil {
		return nil, errors.New("invalid branch id")
	}
	rows, err := database.Since[models.Stock](ctx, r.s.repo.Stock.C, bson.M{"branch_id": b}, after, limit)
	out := make([]contract.Level, len(rows))
	for i, st := range rows {
		out[i] = contract.Level{ID: st.ID.Hex(), ProductID: st.ProductID.Hex(), Qty: st.Qty, UpdatedAt: st.UpdatedAt}
	}
	return out, err
}
