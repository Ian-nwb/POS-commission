// Package sales owns sales, payments, voids, returns, shifts, cash movements, the approvals
// log and sync exceptions. Registers create these records; the module ingests and verifies them.
package sales

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	catc "pos/api/modules/catalog/contract"
	iamc "pos/api/modules/iam/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/controllers"
	"pos/api/modules/sales/internal/repositories"
	"pos/api/modules/sales/internal/services"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

func New(deps module.Deps, cat catc.Reader, org orgc.Reader, iam iamc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("sales", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Audit, deps.Bus, cat, org, iam)}
}

// Ingester is the module's public contract for registers' records.
func (m *Module) Ingester() contract.Ingester { return m.svc.Ingester() }

// Facts is the module's public contract for reporting.
func (m *Module) Facts() contract.Facts { return m.svc.Facts() }

func (m *Module) Name() string                      { return "sales" }
func (m *Module) Core() bool                        { return false }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(ctx context.Context) error    { return m.svc.Seed(ctx) }
func (m *Module) Subscribe(*events.Bus)             {}
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}
