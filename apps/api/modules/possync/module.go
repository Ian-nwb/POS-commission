// Package possync is the register-facing sync gateway: device registration and revocation,
// pushing register records into sales, and the change feed of master data.
package possync

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	catc "pos/api/modules/catalog/contract"
	custc "pos/api/modules/customers/contract"
	iamc "pos/api/modules/iam/contract"
	invc "pos/api/modules/inventory/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/possync/internal/controllers"
	"pos/api/modules/possync/internal/repositories"
	"pos/api/modules/possync/internal/services"
	salc "pos/api/modules/sales/contract"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

// New wires the gateway. inv may be nil when the inventory module is disabled.
func New(deps module.Deps, sales salc.Ingester, cat catc.Reader, org orgc.Reader, iam iamc.Reader, inv invc.Reader, cust custc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("possync", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Audit, deps.Bus, deps.Log, sales, cat, org, iam, inv, cust)}
}

func (m *Module) Name() string                      { return "possync" }
func (m *Module) Core() bool                        { return false }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(context.Context) error        { return nil }
func (m *Module) Subscribe(*events.Bus)             {}
func (m *Module) Run(ctx context.Context)           { m.svc.WatchStale(ctx) }
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}
