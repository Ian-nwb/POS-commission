// Package contract is the only part of the inventory module other modules may import.
package contract

import (
	"context"
	"time"

	"pos/api/internal/database"
)

type Level struct {
	ID        string // the stock row, for feed positions
	ProductID string
	Qty       int64 // milli-units, may be negative
	UpdatedAt time.Time
}

// Events. Payloads are stored as BSON in the outbox.
const (
	EventTransferDispatched = "inventory.transfer_dispatched"
	EventTransferReceived   = "inventory.transfer_received"
	EventStockLow           = "inventory.stock_low"
	EventSaleCosted         = "inventory.sale_costed"
)

// SaleCosted follows every sales.sale_completed once its stock has moved. Costs is the unit cost
// each tracked product left at, by product id; untracked products are absent.
type SaleCosted struct {
	SaleID   string           `bson:"sale_id"`
	BranchID string           `bson:"branch_id"`
	Costs    map[string]int64 `bson:"costs"`
}

type TransferDispatched struct {
	TransferID   string `bson:"transfer_id"`
	Number       string `bson:"number"`
	FromBranchID string `bson:"from_branch_id"`
	ToBranchID   string `bson:"to_branch_id"`
	Lines        int    `bson:"lines"`
	Value        int64  `bson:"value"`
}

type TransferReceived struct {
	TransferID    string `bson:"transfer_id"`
	Number        string `bson:"number"`
	FromBranchID  string `bson:"from_branch_id"`
	ToBranchID    string `bson:"to_branch_id"`
	Discrepancies int    `bson:"discrepancies"`
	Shortage      int64  `bson:"shortage"` // value sent but not received; negative for an overage
}

// StockLow is raised when a product's stock in a branch drops to or below its reorder point.
type StockLow struct {
	BranchID     string `bson:"branch_id"`
	ProductID    string `bson:"product_id"`
	SKU          string `bson:"sku"`
	Name         string `bson:"name"`
	Unit         string `bson:"unit"`
	Qty          int64  `bson:"qty"`
	ReorderPoint int64  `bson:"reorder_point"`
}

type Reader interface {
	// StockSince is the change feed of a branch's stock levels, in (updated_at, id) order after the key.
	StockSince(ctx context.Context, branchID string, after database.Key, limit int) ([]Level, error)
	// SaleCosts returns, per sale id, the unit cost each tracked product left at, by product id.
	SaleCosts(ctx context.Context, saleIDs []string) (map[string]map[string]int64, error)
}
