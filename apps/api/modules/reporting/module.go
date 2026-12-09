// Package reporting owns the dashboard and the sales, profit, promotion and loss-prevention
// reports. Its read models are fed by sales and inventory events and can be rebuilt at any time.
package reporting

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	catc "pos/api/modules/catalog/contract"
	invc "pos/api/modules/inventory/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/reporting/internal/controllers"
	"pos/api/modules/reporting/internal/repositories"
	"pos/api/modules/reporting/internal/services"
	salc "pos/api/modules/sales/contract"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

// New wires the module. inv may be nil when the inventory module is disabled; profit then shows no cost.
func New(deps module.Deps, sales salc.Facts, inv invc.Reader, cat catc.Reader, org orgc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("reporting", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Log, sales, inv, cat, org)}
}

func (m *Module) Name() string                      { return "reporting" }
func (m *Module) Core() bool                        { return false }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(context.Context) error        { return nil }
func (m *Module) Subscribe(bus *events.Bus)         { m.svc.Subscribe(bus) }
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}

// Rebuild projects every sale and return again; see the rebuild-reports command.
func (m *Module) Rebuild(ctx context.Context) (sales, returns int, err error) {
	return m.svc.Rebuild(ctx)
}
