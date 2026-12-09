package services

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/config"
	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/org/contract"
	"pos/api/modules/org/internal/dto"
	"pos/api/modules/org/internal/models"
	"pos/api/modules/org/internal/repositories"
)

type Service struct {
	db    *database.DB
	repo  *repositories.Repositories
	audit *audit.Recorder
	cfg   config.Config
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, cfg config.Config) *Service {
	return &Service{db: db, repo: repo, audit: a, cfg: cfg}
}

func now() time.Time { return time.Now().UTC() }

// Seed creates the company profile and the built-in Cash payment method if missing.
func (s *Service) Seed(ctx context.Context) error {
	t := now()
	if err := s.repo.EnsureCompany(ctx, models.Company{
		ID: models.CompanyID, Name: "Company", Currency: s.cfg.DefaultCurrency, Timezone: s.cfg.DefaultTimezone,
		TaxInclusive: true, Receipt: models.ReceiptSettings{PaperWidth: 80, Footer: "Thank you."}, UpdatedAt: t,
	}); err != nil {
		return err
	}
	return s.repo.EnsureCashMethod(ctx, models.PaymentMethod{
		ID: bson.NewObjectID(), Name: "Cash", Kind: models.PaymentKindCash, BranchIDs: []bson.ObjectID{},
		Active: true, System: true, CreatedAt: t, UpdatedAt: t,
	})
}

// ---- Company ----

func (s *Service) Company(ctx context.Context) (models.Company, error) {
	return s.repo.Company.Get(ctx, bson.M{"_id": models.CompanyID})
}

func (s *Service) UpdateCompany(ctx context.Context, in dto.Company) (models.Company, error) {
	before, err := s.Company(ctx)
	if err != nil {
		return before, err
	}
	after := before
	after.Name, after.LegalName, after.TaxID = in.Name, in.LegalName, in.TaxID
	after.Address, after.Phone, after.Email = in.Address, in.Phone, in.Email
	after.Currency, after.Timezone, after.TaxInclusive = strings.ToUpper(in.Currency), in.Timezone, in.TaxInclusive
	after.Receipt = models.ReceiptSettings(in.Receipt)
	after.UpdatedAt = now()
	return after, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Company.Replace(ctx, models.CompanyID, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "org.company.update", "company", models.CompanyID, before, after)
	})
}

// ---- Branches ----

// Branches lists branches the caller can access. includeArchived adds archived ones.
func (s *Service) Branches(ctx context.Context, includeArchived bool) ([]models.Branch, error) {
	p, _ := auth.FromContext(ctx)
	filter := bson.M{}
	if !includeArchived {
		filter["status"] = models.StatusActive
	}
	if !p.AllBranches {
		ids, err := database.IDs(p.BranchIDs)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$in": ids}
	}
	return s.repo.Branches.All(ctx, filter, bson.D{{Key: "name", Value: 1}})
}

func (s *Service) CreateBranch(ctx context.Context, in dto.BranchCreate) (models.Branch, error) {
	t := now()
	b := models.Branch{ID: bson.NewObjectID(), Code: strings.ToUpper(in.Code), Name: in.Name, Address: in.Address,
		Phone: in.Phone, Timezone: in.Timezone, Status: models.StatusActive, CreatedAt: t, UpdatedAt: t}
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Branches.Insert(ctx, b); err != nil {
			return err
		}
		return s.audit.Record(ctx, "org.branch.create", "branch", b.ID.Hex(), nil, b)
	})
	if database.IsDuplicate(err) {
		return b, apperror.Field("code", "A branch with this code already exists.")
	}
	return b, err
}

func (s *Service) UpdateBranch(ctx context.Context, id bson.ObjectID, in dto.BranchUpdate) (models.Branch, error) {
	before, err := s.repo.Branches.ByID(ctx, id)
	if database.IsNotFound(err) {
		return before, apperror.NotFound("Branch")
	}
	if err != nil {
		return before, err
	}
	after := before
	after.Name, after.Address, after.Phone, after.Timezone = in.Name, in.Address, in.Phone, in.Timezone
	if in.Status != "" {
		after.Status = in.Status
	}
	after.UpdatedAt = now()
	return after, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Branches.Replace(ctx, id, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "org.branch.update", "branch", id.Hex(), before, after)
	})
}

// ---- Registers (branch-scoped via context) ----

func branchID(ctx context.Context) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(auth.BranchFrom(ctx))
	if err != nil {
		return id, apperror.BadRequest("BRANCH_REQUIRED", "Select a branch first.")
	}
	return id, nil
}

func (s *Service) Registers(ctx context.Context) ([]models.Register, error) {
	bid, err := branchID(ctx)
	if err != nil {
		return nil, err
	}
	return s.repo.Registers.All(ctx, bson.M{"branch_id": bid}, bson.D{{Key: "code", Value: 1}})
}

func (s *Service) CreateRegister(ctx context.Context, in dto.Register) (models.Register, error) {
	bid, err := branchID(ctx)
	if err != nil {
		return models.Register{}, err
	}
	t := now()
	r := models.Register{ID: bson.NewObjectID(), BranchID: bid, Code: strings.ToUpper(in.Code), Name: in.Name,
		Status: models.StatusActive, CreatedAt: t, UpdatedAt: t}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Registers.Insert(ctx, r); err != nil {
			return err
		}
		return s.audit.Record(ctx, "org.register.create", "register", r.ID.Hex(), nil, r)
	})
	if database.IsDuplicate(err) {
		return r, apperror.Field("code", "This branch already has a register with this code.")
	}
	return r, err
}

func (s *Service) UpdateRegister(ctx context.Context, id bson.ObjectID, in dto.Register) (models.Register, error) {
	bid, err := branchID(ctx)
	if err != nil {
		return models.Register{}, err
	}
	before, err := s.repo.Registers.Get(ctx, bson.M{"_id": id, "branch_id": bid})
	if database.IsNotFound(err) {
		return before, apperror.NotFound("Register")
	}
	if err != nil {
		return before, err
	}
	after := before
	after.Code, after.Name = strings.ToUpper(in.Code), in.Name
	if in.Status != "" {
		after.Status = in.Status
	}
	after.UpdatedAt = now()
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Registers.Replace(ctx, id, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "org.register.update", "register", id.Hex(), before, after)
	})
	if database.IsDuplicate(err) {
		return after, apperror.Field("code", "This branch already has a register with this code.")
	}
	return after, err
}

// ---- Contract implementation ----

// Reader exposes branch lookups to other modules.
func (s *Service) Reader() contract.Reader { return reader{s} }

type reader struct{ s *Service }

func (r reader) Company(ctx context.Context) (contract.Company, error) {
	c, err := r.s.Company(ctx)
	return contract.Company{Name: c.Name, LegalName: c.LegalName, TaxID: c.TaxID, Address: c.Address, Phone: c.Phone, Email: c.Email,
		Currency: c.Currency, Timezone: c.Timezone, TaxInclusive: c.TaxInclusive,
		Receipt: contract.Receipt{Header: c.Receipt.Header, Footer: c.Receipt.Footer, PaperWidth: c.Receipt.PaperWidth, ShowTaxBreakdown: c.Receipt.ShowTaxBreakdown}}, err
}

func hexes(ids []bson.ObjectID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.Hex()
	}
	return out
}

func registerContract(rs []models.Register) []contract.Register {
	out := make([]contract.Register, len(rs))
	for i, g := range rs {
		out[i] = contract.Register{ID: g.ID.Hex(), BranchID: g.BranchID.Hex(), Code: g.Code, Name: g.Name, Active: g.Status == models.StatusActive}
	}
	return out
}

func (r reader) Registers(ctx context.Context, ids []string) ([]contract.Register, error) {
	oids, err := database.IDs(ids)
	if err != nil {
		return nil, apperror.Field("register_id", "Unknown register.")
	}
	rs, err := r.s.repo.Registers.All(ctx, bson.M{"_id": bson.M{"$in": oids}}, nil)
	return registerContract(rs), err
}

func (r reader) BranchRegisters(ctx context.Context, branchID string) ([]contract.Register, error) {
	b, err := bson.ObjectIDFromHex(branchID)
	if err != nil {
		return nil, apperror.Field("branch_id", "Unknown branch.")
	}
	rs, err := r.s.repo.Registers.All(ctx, bson.M{"branch_id": b}, bson.D{{Key: "code", Value: 1}})
	return registerContract(rs), err
}

func (r reader) PaymentMethods(ctx context.Context) ([]contract.PaymentMethod, error) {
	ms, err := r.s.repo.PaymentMethods.All(ctx, bson.M{}, bson.D{{Key: "sort_order", Value: 1}, {Key: "name", Value: 1}})
	out := make([]contract.PaymentMethod, len(ms))
	for i, m := range ms {
		out[i] = contract.PaymentMethod{ID: m.ID.Hex(), Name: m.Name, Kind: m.Kind, RequiresReference: m.RequiresReference,
			BranchIDs: hexes(m.BranchIDs), SortOrder: m.SortOrder, Active: m.Active}
	}
	return out, err
}

func (r reader) DiscountTypes(ctx context.Context) ([]contract.DiscountType, error) {
	ds, err := r.s.repo.DiscountTypes.All(ctx, bson.M{}, bson.D{{Key: "name", Value: 1}})
	out := make([]contract.DiscountType, len(ds))
	for i, d := range ds {
		out[i] = contract.DiscountType{ID: d.ID.Hex(), Name: d.Name, Method: d.Method, Value: d.Value, Scope: d.Scope,
			RequiresReference: d.RequiresReference, ReferenceLabel: d.ReferenceLabel, RequiresApproval: d.RequiresApproval,
			TaxExempt: d.TaxExempt, Active: d.Active}
	}
	return out, err
}

func (r reader) TaxRates(ctx context.Context) ([]contract.TaxRate, error) {
	rs, err := r.s.TaxRates(ctx)
	out := make([]contract.TaxRate, len(rs))
	for i, t := range rs {
		out[i] = contract.TaxRate{ID: t.ID.Hex(), Name: t.Name, RateBP: t.RateBP, IsDefault: t.IsDefault, Active: t.Active}
	}
	return out, err
}

func (r reader) Branches(ctx context.Context, ids []string) ([]contract.Branch, error) {
	oids, err := database.IDs(ids)
	if err != nil {
		return nil, apperror.Field("branch_ids", err.Error())
	}
	bs, err := r.s.repo.Branches.All(ctx, bson.M{"_id": bson.M{"$in": oids}}, nil)
	if err != nil {
		return nil, err
	}
	out := make([]contract.Branch, len(bs))
	for i, b := range bs {
		out[i] = contract.Branch{ID: b.ID.Hex(), Code: b.Code, Name: b.Name, Timezone: b.Timezone, Active: b.Status == models.StatusActive}
	}
	return out, nil
}
