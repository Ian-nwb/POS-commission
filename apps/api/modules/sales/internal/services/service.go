// Package services is the sales module's business logic: ingesting what registers push,
// verifying it, and the back-office queries and documents.
package services

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/export"
	catc "pos/api/modules/catalog/contract"
	iamc "pos/api/modules/iam/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
	"pos/api/modules/sales/internal/repositories"
)

// Permissions checked on records that registers push; the register enforces them offline.
const (
	PermSell         = "sales.sell"
	PermVoid         = "sales.void.approve"
	PermReturn       = "sales.return.approve"
	PermDiscount     = "sales.discount.approve"
	PermOverride     = "sales.price.override"
	PermShiftApprove = "sales.shift.approve"
)

// ClockSkew is how far ahead of the server a register's clock may run before it's flagged.
const ClockSkew = 5 * time.Minute

type Service struct {
	db      *database.DB
	repo    *repositories.Repositories
	audit   *audit.Recorder
	bus     *events.Bus
	catalog catc.Reader
	org     orgc.Reader
	iam     iamc.Reader
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, bus *events.Bus, cat catc.Reader, org orgc.Reader, iam iamc.Reader) *Service {
	return &Service{db: db, repo: repo, audit: a, bus: bus, catalog: cat, org: org, iam: iam}
}

func now() time.Time { return time.Now().UTC() }

func branchOf(ctx context.Context) bson.ObjectID {
	id, _ := bson.ObjectIDFromHex(auth.BranchFrom(ctx))
	return id
}

func who(ctx context.Context) models.Person {
	p, _ := auth.FromContext(ctx)
	return models.Person{ID: p.UserID, Name: p.Name}
}

func (s *Service) Seed(ctx context.Context) error {
	return s.repo.EnsureSettings(ctx, models.Settings{ID: models.SettingsID, OverShortThreshold: 10000, UpdatedAt: now()})
}

func (s *Service) Settings(ctx context.Context) (models.Settings, error) {
	return s.repo.Settings.Get(ctx, bson.M{"_id": models.SettingsID})
}

func (s *Service) UpdateSettings(ctx context.Context, in dto.Settings) (models.Settings, error) {
	before, err := s.Settings(ctx)
	if err != nil {
		return before, err
	}
	after := before
	after.OverShortThreshold, after.UpdatedAt = in.OverShortThreshold, now()
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Settings.Replace(ctx, models.SettingsID, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "sales.settings.update", "settings", models.SettingsID, before, after)
	})
	return after, err
}

// docTable starts a document with the company and branch header, in the branch's timezone.
func (s *Service) docTable(ctx context.Context, title string, branch bson.ObjectID) (export.Table, error) {
	c, err := s.org.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	bs, err := s.org.Branches(ctx, []string{branch.Hex()})
	if err != nil {
		return export.Table{}, err
	}
	t := export.Table{Title: title, Company: c.Name, Timezone: c.Timezone, GeneratedBy: who(ctx).Name}
	if len(bs) == 1 {
		t.Company += " · " + bs[0].Name + " (" + bs[0].Code + ")"
		if bs[0].Timezone != "" {
			t.Timezone = bs[0].Timezone
		}
	}
	return t, nil
}

// branchZone is the branch's timezone, for turning business dates into time ranges.
func (s *Service) branchZone(ctx context.Context, branch bson.ObjectID) *time.Location {
	bs, err := s.org.Branches(ctx, []string{branch.Hex()})
	if err == nil && len(bs) == 1 {
		if loc, err := time.LoadLocation(bs[0].Timezone); err == nil {
			return loc
		}
	}
	return time.UTC
}
