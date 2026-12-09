// Package iam owns users, roles, permissions and sign-in.
package iam

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	"pos/api/modules/iam/contract"
	"pos/api/modules/iam/internal/controllers"
	"pos/api/modules/iam/internal/repositories"
	"pos/api/modules/iam/internal/services"
	orgc "pos/api/modules/org/contract"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

func New(deps module.Deps, org orgc.Reader) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("iam", permissions)
	return &Module{deps: deps, repo: repo,
		svc: services.New(deps.DB, repo, deps.Audit, deps.Tokens, deps.Perms, deps.Cfg, org)}
}

// Reader is the module's public query contract.
func (m *Module) Reader() contract.Reader { return m.svc.Reader() }

func (m *Module) Name() string                      { return "iam" }
func (m *Module) Core() bool                        { return true }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(ctx context.Context) error    { return m.svc.Seed(ctx, m.deps.Log) }
func (m *Module) Subscribe(*events.Bus)             {}
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc, m.deps.Cfg), mw.Authenticate(m.deps.Tokens))
}
