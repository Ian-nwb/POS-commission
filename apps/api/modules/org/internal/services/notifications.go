package services

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	invc "pos/api/modules/inventory/contract"
	"pos/api/modules/org/internal/models"
	psc "pos/api/modules/possync/contract"
	salc "pos/api/modules/sales/contract"
)

const consumer = "org.notifications"

// Permissions some notifications are limited to. They belong to other modules; only the
// strings are repeated here.
const (
	permSyncExceptions = "sales.exceptions.manage"
	permDevices        = "possync.devices.manage"
)

// Subscribe turns other modules' events into notifications.
func (s *Service) Subscribe(bus *events.Bus) {
	bus.Subscribe(invc.EventStockLow, consumer, decode(s.stockLow))
	bus.Subscribe(invc.EventTransferDispatched, consumer, decode(s.transferDispatched))
	bus.Subscribe(invc.EventTransferReceived, consumer, decode(s.transferReceived))
	bus.Subscribe(salc.EventSyncException, consumer, decode(s.syncException))
	bus.Subscribe(psc.EventRegisterStale, consumer, decode(s.registerStale))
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

func (s *Service) notify(ctx context.Context, branchID, kind, perm, title, body, link string) error {
	b, err := bson.ObjectIDFromHex(branchID)
	if err != nil {
		return nil // nothing to attach it to
	}
	return s.repo.Notifications.Insert(ctx, models.Notification{ID: bson.NewObjectID(), BranchID: b, Kind: kind, Title: title,
		Body: body, Link: link, Perm: perm, CreatedAt: now(), ReadBy: []string{}})
}

// branchLabel is "Name (CODE)", or the ID if the branch is gone.
func (s *Service) branchLabel(ctx context.Context, id string) string {
	oid, _ := bson.ObjectIDFromHex(id)
	b, err := s.repo.Branches.ByID(ctx, oid)
	if err != nil {
		return id
	}
	return b.Name + " (" + b.Code + ")"
}

func (s *Service) stockLow(ctx context.Context, e invc.StockLow) error {
	return s.notify(ctx, e.BranchID, models.NotifyLowStock, "", "Low stock: "+e.Name,
		fmt.Sprintf("%s (%s) is down to %s %s, at or below its reorder point of %s.", e.Name, e.SKU, units.FormatQty(e.Qty), e.Unit, units.FormatQty(e.ReorderPoint)),
		"/inventory/reorder")
}

func (s *Service) transferDispatched(ctx context.Context, e invc.TransferDispatched) error {
	return s.notify(ctx, e.ToBranchID, models.NotifyTransferIncoming, "", "Incoming transfer "+e.Number,
		fmt.Sprintf("%d %s on the way from %s, worth %s at cost. Receive it when it arrives.", e.Lines, plural(e.Lines, "product", "products"),
			s.branchLabel(ctx, e.FromBranchID), units.FormatMoney(e.Value)),
		"/inventory/transfers/"+e.TransferID)
}

// transferReceived tells the sending branch only when what arrived differs from what was sent.
func (s *Service) transferReceived(ctx context.Context, e invc.TransferReceived) error {
	if e.Discrepancies == 0 {
		return nil
	}
	what := "short by " + units.FormatMoney(e.Shortage)
	if e.Shortage < 0 {
		what = "over by " + units.FormatMoney(-e.Shortage)
	}
	return s.notify(ctx, e.FromBranchID, models.NotifyTransferReceived, "", "Transfer "+e.Number+" received with differences",
		fmt.Sprintf("%s received %d %s different from what was sent, %s at cost.", s.branchLabel(ctx, e.ToBranchID), e.Discrepancies,
			plural(e.Discrepancies, "line", "lines"), what),
		"/inventory/transfers/"+e.TransferID)
}

func (s *Service) syncException(ctx context.Context, e salc.SyncException) error {
	return s.notify(ctx, e.BranchID, models.NotifySyncException, permSyncExceptions, "Sync exception to review", e.Message, "/sales/exceptions")
}

func (s *Service) registerStale(ctx context.Context, e psc.RegisterStale) error {
	var why string
	switch {
	case e.Pending > 0:
		why = fmt.Sprintf("It last reported %d %s not yet synced.", e.Pending, plural(e.Pending, "record", "records"))
	case e.OpenShift:
		why = "It has an open shift."
	}
	hours := int(time.Since(e.LastSeenAt).Hours())
	return s.notify(ctx, e.BranchID, models.NotifyRegisterStale, permDevices, "Register "+e.RegisterCode+" is not syncing",
		fmt.Sprintf("%s has not synced for %d hours. %s Check its internet connection.", e.RegisterName, hours, why),
		"/sales/registers")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// visible limits notifications to the caller's branches and permissions.
func visible(ctx context.Context) (bson.M, string) {
	p, _ := auth.FromContext(ctx)
	f := bson.M{}
	if !p.AllBranches {
		ids, _ := database.IDs(p.BranchIDs)
		f["branch_id"] = bson.M{"$in": ids}
	}
	if !p.Has(auth.AllPermissions) {
		f["perm"] = bson.M{"$in": append([]string{""}, p.Permissions...)}
	}
	return f, p.UserID
}

func (s *Service) Notifications(ctx context.Context, p pagination.Params, unread bool) (pagination.List[models.Notification], error) {
	f, uid := visible(ctx)
	if unread {
		f["read_by"] = bson.M{"$ne": uid}
	}
	items, total, err := s.repo.Notifications.Page(ctx, f, p, map[string]string{"created_at": "created_at"},
		bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}})
	for i := range items {
		for _, r := range items[i].ReadBy {
			items[i].Read = items[i].Read || r == uid
		}
	}
	return pagination.NewList(items, p, total), err
}

func (s *Service) UnreadCount(ctx context.Context) (int64, error) {
	f, uid := visible(ctx)
	f["read_by"] = bson.M{"$ne": uid}
	return s.repo.Notifications.C.CountDocuments(ctx, f)
}

// MarkRead marks one notification (or every visible one, when id is nil) read for the caller.
func (s *Service) MarkRead(ctx context.Context, id *bson.ObjectID) error {
	f, uid := visible(ctx)
	f["read_by"] = bson.M{"$ne": uid}
	if id != nil {
		f["_id"] = *id
		res, err := s.repo.Notifications.C.UpdateOne(ctx, f, bson.M{"$addToSet": bson.M{"read_by": uid}})
		if err == nil && res.MatchedCount == 0 {
			if n, _ := s.repo.Notifications.C.CountDocuments(ctx, bson.M{"_id": *id}); n == 0 {
				return apperror.NotFound("Notification")
			}
		}
		return err
	}
	_, err := s.repo.Notifications.C.UpdateMany(ctx, f, bson.M{"$addToSet": bson.M{"read_by": uid}})
	return err
}
