// Package services is the register-facing sync gateway. It owns devices and composes the other
// modules only through their contracts.
package services

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/httpx"
	catc "pos/api/modules/catalog/contract"
	custc "pos/api/modules/customers/contract"
	iamc "pos/api/modules/iam/contract"
	invc "pos/api/modules/inventory/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/possync/internal/dto"
	"pos/api/modules/possync/internal/models"
	"pos/api/modules/possync/internal/repositories"
	salc "pos/api/modules/sales/contract"
)

// StaleAfter is how long a register may go without syncing before the back office flags it.
const StaleAfter = 4 * time.Hour

type Service struct {
	db        *database.DB
	repo      *repositories.Repositories
	audit     *audit.Recorder
	sales     salc.Ingester
	catalog   catc.Reader
	org       orgc.Reader
	iam       iamc.Reader
	inventory invc.Reader  // nil when the inventory module is disabled
	customers custc.Reader // nil when the customers module is disabled
	bus       *events.Bus
	log       *slog.Logger
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, bus *events.Bus, log *slog.Logger, sales salc.Ingester, cat catc.Reader, org orgc.Reader, iam iamc.Reader, inv invc.Reader, cust custc.Reader) *Service {
	return &Service{db: db, repo: repo, audit: a, bus: bus, log: log, sales: sales, catalog: cat, org: org, iam: iam, inventory: inv, customers: cust}
}

func now() time.Time { return time.Now().UTC() }

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// ---- Devices ----

type RegisterStatus struct {
	Register  orgc.Register   `json:"register"`
	Device    *models.Device  `json:"device"`
	OpenShift *salc.OpenShift `json:"open_shift"`
	Stale     bool            `json:"stale"` // hasn't synced for longer than StaleAfter
}

// Registers lists the branch's registers with their device and sync status.
func (s *Service) Registers(ctx context.Context) ([]RegisterStatus, error) {
	branch := auth.BranchFrom(ctx)
	regs, err := s.org.BranchRegisters(ctx, branch)
	if err != nil {
		return nil, err
	}
	b, _ := bson.ObjectIDFromHex(branch)
	devices, err := s.repo.Devices.All(ctx, bson.M{"branch_id": b, "revoked_at": nil}, nil)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(regs))
	for i, r := range regs {
		ids[i] = r.ID
	}
	shifts, err := s.sales.OpenShifts(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]RegisterStatus, len(regs))
	for i, r := range regs {
		out[i] = RegisterStatus{Register: r}
		for _, d := range devices {
			if d.RegisterID.Hex() == r.ID {
				out[i].Device = &d
				last := d.LastPushAt
				if last == nil || d.LastPullAt != nil && d.LastPullAt.After(*last) {
					last = d.LastPullAt
				}
				out[i].Stale = last == nil || now().Sub(*last) > StaleAfter
			}
		}
		for _, sh := range shifts {
			if sh.RegisterID == r.ID {
				out[i].OpenShift = &sh
			}
		}
	}
	return out, nil
}

type Registration struct {
	Device models.Device `json:"device"`
	Token  string        `json:"token"` // shown once
}

// RegisterDevice sets up a counter PC as one of the branch's registers.
func (s *Service) RegisterDevice(ctx context.Context, in dto.DeviceCreate) (Registration, error) {
	branch := auth.BranchFrom(ctx)
	regs, err := s.org.Registers(ctx, []string{in.RegisterID})
	if err != nil {
		return Registration{}, err
	}
	if len(regs) != 1 || regs[0].BranchID != branch {
		return Registration{}, apperror.Field("register_id", "Choose a register of this branch.")
	}
	if !regs[0].Active {
		return Registration{}, apperror.Field("register_id", "This register is archived.")
	}
	rid, _ := bson.ObjectIDFromHex(in.RegisterID)
	if cur, err := s.repo.Devices.Get(ctx, bson.M{"register_id": rid, "revoked_at": nil}); err == nil {
		return Registration{}, apperror.Conflict("REGISTER_IN_USE", "Register "+regs[0].Code+" is already set up on \""+cur.Name+"\". Revoke that device first.")
	} else if !database.IsNotFound(err) {
		return Registration{}, err
	}
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	p, _ := auth.FromContext(ctx)
	b, _ := bson.ObjectIDFromHex(branch)
	d := models.Device{ID: bson.NewObjectID(), TokenHash: hex.EncodeToString(hashToken(token)), BranchID: b, RegisterID: rid,
		Name: in.Name, CreatedBy: p.Name, CreatedAt: now()}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Devices.Insert(ctx, d); err != nil {
			return err
		}
		return s.audit.Record(ctx, "possync.device.register", "device", d.ID.Hex(), nil, d)
	})
	return Registration{Device: d, Token: token}, err
}

func (s *Service) RevokeDevice(ctx context.Context, id bson.ObjectID) (models.Device, error) {
	b, _ := bson.ObjectIDFromHex(auth.BranchFrom(ctx))
	d, err := s.repo.Devices.Get(ctx, bson.M{"_id": id, "branch_id": b})
	if err != nil {
		return d, apperror.NotFound("Device")
	}
	if d.RevokedAt != nil {
		return d, apperror.Conflict("ALREADY_REVOKED", "This device was already revoked.")
	}
	before := d
	t := now()
	p, _ := auth.FromContext(ctx)
	d.RevokedAt, d.RevokedBy = &t, p.Name
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Devices.Replace(ctx, d.ID, d); err != nil {
			return err
		}
		return s.audit.Record(ctx, "possync.device.revoke", "device", d.ID.Hex(), before, d)
	})
	return d, err
}

var errBadToken = apperror.New(apperror.KindUnauthorized, "DEVICE_REVOKED", "This register is not set up or was revoked. Ask a manager to set it up again.")

// Authenticate resolves a device token to an active device.
func (s *Service) Authenticate(ctx context.Context, token string) (models.Device, error) {
	if token == "" {
		return models.Device{}, errBadToken
	}
	d, err := s.repo.Devices.Get(ctx, bson.M{"token_hash": hex.EncodeToString(hashToken(token))})
	if database.IsNotFound(err) || err == nil && d.RevokedAt != nil {
		return d, errBadToken
	}
	return d, err
}

// ---- Push ----

func source(d models.Device, via string) salc.Source {
	return salc.Source{DeviceID: d.ID.Hex(), BranchID: d.BranchID.Hex(), RegisterID: d.RegisterID.Hex(), ReceivedAt: now(), Via: via}
}

// ingest applies records in the order given and tallies the outcomes.
func (s *Service) ingest(ctx context.Context, src salc.Source, recs []dto.Record) (dto.ImportResult, error) {
	out := dto.ImportResult{Results: make([]salc.Result, 0, len(recs))}
	for _, r := range recs {
		src.ReceivedAt = now()
		res, err := s.sales.Ingest(ctx, src, r.Contract())
		if err != nil {
			return out, err
		}
		switch res.Status {
		case salc.Accepted:
			out.Accepted++
		case salc.Duplicate:
			out.Duplicate++
		case salc.Retry:
			out.Retry++
		}
		out.Results = append(out.Results, res)
	}
	return out, nil
}

func (s *Service) Push(ctx context.Context, d models.Device, in dto.Push) (dto.PushResult, error) {
	res, err := s.ingest(ctx, source(d, "push"), in.Records)
	if err != nil {
		return dto.PushResult{}, err
	}
	t := now()
	pending := max(in.Device.Pending-res.Accepted-res.Duplicate, 0)
	_, err = s.repo.Devices.C.UpdateOne(ctx, bson.M{"_id": d.ID}, bson.M{"$set": bson.M{
		"last_seen_at": t, "last_push_at": t, "stale_notified_at": nil, "app_version": in.Device.AppVersion, "pending": pending,
		"oldest_pending_at": in.Device.OldestPendingAt, "persisted": in.Device.Persisted,
	}})
	return dto.PushResult{Results: res.Results, ServerTime: t}, err
}

// ---- Emergency export ----

// Import ingests an emergency export downloaded from a register, after checking its signature:
// an HMAC-SHA256 of the payload keyed with the SHA-256 of the device token.
func (s *Service) Import(ctx context.Context, file []byte) (dto.ImportResult, error) {
	bad := apperror.Field("file", "This isn't a valid export file from a register, or it was changed after it was downloaded.")
	var f dto.ExportFile
	if json.Unmarshal(file, &f) != nil || httpx.Validate(f) != nil {
		return dto.ImportResult{}, bad
	}
	var p dto.ExportPayload
	if json.Unmarshal([]byte(f.Payload), &p) != nil || httpx.Validate(p) != nil {
		return dto.ImportResult{}, bad
	}
	id, _ := bson.ObjectIDFromHex(p.DeviceID)
	d, err := s.repo.Devices.ByID(ctx, id) // revoked devices too: this is how their last records are recovered
	if database.IsNotFound(err) {
		return dto.ImportResult{}, bad
	}
	if err != nil {
		return dto.ImportResult{}, err
	}
	if d.BranchID.Hex() != auth.BranchFrom(ctx) {
		return dto.ImportResult{}, apperror.Field("file", "This file comes from a register of another branch. Switch to that branch to import it.")
	}
	key, err := hex.DecodeString(d.TokenHash)
	if err != nil {
		return dto.ImportResult{}, err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(f.Payload))
	sig, _ := hex.DecodeString(f.Signature)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return dto.ImportResult{}, bad
	}
	res, err := s.ingest(ctx, source(d, "import"), p.Records)
	if err != nil {
		return res, err
	}
	summary := map[string]any{"device": d.Name, "records": len(p.Records), "accepted": res.Accepted, "duplicate": res.Duplicate, "retry": res.Retry}
	return res, s.audit.Record(ctx, "possync.import", "device", d.ID.Hex(), nil, summary)
}
