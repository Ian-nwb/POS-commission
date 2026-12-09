// Package inventory owns stock levels, the stock ledger, suppliers, stock in, adjustments and counts.
package inventory

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/inventory/contract"
	"pos/api/modules/inventory/internal/controllers"
	"pos/api/modules/inventory/internal/repositories"
	"pos/api/modules/inventory/internal/services"
	orgc "pos/api/modules/org/contract"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

func New(deps module.Deps, cat catc.Reader, org orgc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("inventory", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Audit, deps.Bus, cat, org)}
}

func (m *Module) Name() string                      { return "inventory" }
func (m *Module) Core() bool                        { return false }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(ctx context.Context) error    { return m.svc.Seed(ctx) }
func (m *Module) Subscribe(bus *events.Bus)         { m.svc.Subscribe(bus) }

// Reader is the module's public query contract.
func (m *Module) Reader() contract.Reader { return m.svc.Reader() }
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}
