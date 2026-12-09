// Package org owns the company profile, branches, registers and sales settings.
package org

import (
	"context"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	mw "pos/api/internal/middlewares"
	"pos/api/modules/org/contract"
	"pos/api/modules/org/internal/controllers"
	"pos/api/modules/org/internal/repositories"
	"pos/api/modules/org/internal/services"
)

type Module struct {
	deps module.Deps
	repo *repositories.Repositories
	svc  *services.Service
}

func New(deps module.Deps) *Module {
	repo := repositories.New(deps.DB)
	deps.Perms.Add("org", permissions)
	return &Module{deps: deps, repo: repo, svc: services.New(deps.DB, repo, deps.Audit, deps.Cfg)}
}

func (m *Module) Name() string                      { return "org" }
func (m *Module) Core() bool                        { return true }
func (m *Module) Indexes(ctx context.Context) error { return m.repo.Indexes(ctx) }
func (m *Module) Seed(ctx context.Context) error    { return m.svc.Seed(ctx) }
func (m *Module) Subscribe(bus *events.Bus)         { m.svc.Subscribe(bus) }
func (m *Module) Reader() contract.Reader           { return m.svc.Reader() }
func (m *Module) Routes(api fiber.Router) {
	registerRoutes(api, controllers.New(m.svc), mw.Authenticate(m.deps.Tokens))
}
