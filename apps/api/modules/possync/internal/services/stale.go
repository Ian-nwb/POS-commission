package services

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/modules/possync/contract"
)

// WatchStale checks every few minutes for registers that stopped syncing while they still had
// work on them. A register idle after its shift closed is normal and not reported.
func (s *Service) WatchStale(ctx context.Context) {
	t := time.NewTicker(5 * time.Minute)
	defer t.Stop()
	for {
		if err := s.flagStale(ctx); err != nil && ctx.Err() == nil {
			s.log.Error("stale register check failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Service) flagStale(ctx context.Context) error {
	ds, err := s.repo.Devices.All(ctx, bson.M{"revoked_at": nil, "stale_notified_at": nil,
		"last_seen_at": bson.M{"$lt": now().Add(-StaleAfter)}}, nil)
	if err != nil || len(ds) == 0 {
		return err
	}
	ids := make([]string, len(ds))
	for i, d := range ds {
		ids[i] = d.RegisterID.Hex()
	}
	shifts, err := s.sales.OpenShifts(ctx, ids)
	if err != nil {
		return err
	}
	open := map[string]bool{}
	for _, sh := range shifts {
		open[sh.RegisterID] = true
	}
	regs, err := s.org.Registers(ctx, ids)
	if err != nil {
		return err
	}
	for _, d := range ds {
		if d.Pending == 0 && !open[d.RegisterID.Hex()] {
			continue
		}
		ev := contract.RegisterStale{BranchID: d.BranchID.Hex(), RegisterID: d.RegisterID.Hex(), LastSeenAt: *d.LastSeenAt,
			Pending: d.Pending, OpenShift: open[d.RegisterID.Hex()]}
		for _, r := range regs {
			if r.ID == ev.RegisterID {
				ev.RegisterName, ev.RegisterCode = r.Name, r.Code
			}
		}
		if err := s.db.Tx(ctx, func(ctx context.Context) error {
			// The condition makes a second server instance skip a device already flagged.
			res, err := s.repo.Devices.C.UpdateOne(ctx, bson.M{"_id": d.ID, "stale_notified_at": nil},
				bson.M{"$set": bson.M{"stale_notified_at": now()}})
			if err != nil || res.ModifiedCount == 0 {
				return err
			}
			return s.bus.Publish(ctx, contract.EventRegisterStale, ev)
		}); err != nil {
			return err
		}
	}
	return nil
}
