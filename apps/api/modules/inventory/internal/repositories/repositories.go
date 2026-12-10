package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/inventory/internal/models"
)

type Repositories struct {
	Stock           database.Repo[models.Stock]
	Ledger          database.Repo[models.Movement]
	Suppliers       database.Repo[models.Supplier]
	StockIns        database.Repo[models.StockIn]
	Adjustments     database.Repo[models.Adjustment]
	Counts          database.Repo[models.Count]
	Transfers       database.Repo[models.Transfer]
	PurchaseOrders  database.Repo[models.PurchaseOrder]
	SupplierReturns database.Repo[models.SupplierReturn]
	Settings        database.Repo[models.Settings]
	Counters        *mongo.Collection
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Stock:           database.NewRepo[models.Stock](db, models.StockCollection),
		Ledger:          database.NewRepo[models.Movement](db, models.LedgerCollection),
		Suppliers:       database.NewRepo[models.Supplier](db, models.SupplierCollection),
		StockIns:        database.NewRepo[models.StockIn](db, models.StockInCollection),
		Adjustments:     database.NewRepo[models.Adjustment](db, models.AdjustmentCollection),
		Counts:          database.NewRepo[models.Count](db, models.CountCollection),
		Transfers:       database.NewRepo[models.Transfer](db, models.TransferCollection),
		PurchaseOrders:  database.NewRepo[models.PurchaseOrder](db, models.PurchaseOrderCollection),
		SupplierReturns: database.NewRepo[models.SupplierReturn](db, models.SupplierReturnCollection),
		Settings:        database.NewRepo[models.Settings](db, models.SettingsCollection),
		Counters:        db.Collection(models.CounterCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	oneOpenCount := mongo.IndexModel{Keys: bson.D{{Key: "branch_id", Value: 1}},
		Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"status": models.StatusOpen}).SetName("one_open_count_per_branch")}
	byBranchDate := bson.D{{Key: "branch_id", Value: 1}, {Key: "created_at", Value: -1}}
	for c, ix := range map[*mongo.Collection][]mongo.IndexModel{
		r.Stock.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "product_id", Value: 1}}, true),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "qty", Value: 1}}, false),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "location", Value: 1}}, false),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "updated_at", Value: 1}, {Key: "_id", Value: 1}}, false),
		},
		r.Ledger.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "product_id", Value: 1}, {Key: "at", Value: -1}}, false),
			database.Index(bson.D{{Key: "ref_id", Value: 1}}, false),
		},
		r.Suppliers.C: {database.Index(bson.D{{Key: "name", Value: 1}}, true)},
		r.StockIns.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(byBranchDate, false),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "lines.product_id", Value: 1}, {Key: "created_at", Value: -1}}, false),
		},
		r.Adjustments.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(byBranchDate, false),
		},
		r.PurchaseOrders.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(byBranchDate, false),
		},
		r.SupplierReturns.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(byBranchDate, false),
		},
		r.Counts.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(byBranchDate, false),
			oneOpenCount,
		},
		r.Transfers.C: {
			database.Index(bson.D{{Key: "from_branch_id", Value: 1}, {Key: "number", Value: 1}}, true),
			database.Index(bson.D{{Key: "from_branch_id", Value: 1}, {Key: "created_at", Value: -1}}, false),
			database.Index(bson.D{{Key: "to_branch_id", Value: 1}, {Key: "created_at", Value: -1}}, false),
			// In-transit stock per destination and product.
			database.Index(bson.D{{Key: "status", Value: 1}, {Key: "to_branch_id", Value: 1}, {Key: "lines.product_id", Value: 1}}, false),
		},
	} {
		if _, err := c.Indexes().CreateMany(ctx, ix); err != nil {
			return err
		}
	}
	return nil
}

// StockFor returns the stock rows of a branch for the given products, keyed by product id.
func (r *Repositories) StockFor(ctx context.Context, branch bson.ObjectID, products []bson.ObjectID) (map[bson.ObjectID]models.Stock, error) {
	rows, err := r.Stock.All(ctx, bson.M{"branch_id": branch, "product_id": bson.M{"$in": products}}, nil)
	out := make(map[bson.ObjectID]models.Stock, len(rows))
	for _, s := range rows {
		out[s.ProductID] = s
	}
	return out, err
}

// EnsureSettings creates the settings document with defaults if it doesn't exist.
func (r *Repositories) EnsureSettings(ctx context.Context, s models.Settings) error {
	_, err := r.Settings.C.UpdateOne(ctx, bson.M{"_id": models.SettingsID}, bson.M{"$setOnInsert": s}, options.UpdateOne().SetUpsert(true))
	return err
}
