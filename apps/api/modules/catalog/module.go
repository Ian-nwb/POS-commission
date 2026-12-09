// Package catalog owns products, categories, prices, price history and promos.
package catalog

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	"pos/api/modules/catalog/contract"
	"pos/api/modules/catalog/internal/controllers"
	"pos/api/modules/catalog/internal/repositories"
	"pos/api/modules/catalog/internal/services"
	orgc "pos/api/modules/org/contract"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

func New(deps module.Deps, org orgc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("catalog", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Audit, deps.Bus, org)}
}

func (m *Module) Name() string                      { return "catalog" }
func (m *Module) Core() bool                        { return false }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(context.Context) error        { return nil }
func (m *Module) Subscribe(*events.Bus)             {}
func (m *Module) Reader() contract.Reader           { return m.svc.Reader() }
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}
