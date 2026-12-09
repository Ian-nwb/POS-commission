// Package module defines the contract every business module implements and the registry that boots them.
package module

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/gofiber/fiber/v3"

	"pos/api/internal/config"
	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
)

// Deps are the shared services handed to every module.
type Deps struct {
	Cfg    config.Config
	Log    *slog.Logger
	DB     *database.DB
	Bus    *events.Bus
	Audit  *audit.Recorder
	Tokens *auth.Tokens
	Perms  *auth.Catalog
}

type Module interface {
	Name() string
	// Core modules can't be disabled.
	Core() bool
	Indexes(ctx context.Context) error
	// Seed creates required defaults; it must be safe to run on every boot.
	Seed(ctx context.Context) error
	Routes(api fiber.Router)
	Subscribe(bus *events.Bus)
}

// Runner is implemented by modules with background work; Run blocks until ctx is cancelled.
type Runner interface {
	Run(ctx context.Context)
}

// Enabled filters modules by ENABLED_MODULES. An empty list enables everything.
func Enabled(all []Module, names []string) ([]Module, error) {
	if len(names) == 0 {
		return all, nil
	}
	known := map[string]bool{}
	var out []Module
	for _, m := range all {
		known[m.Name()] = true
		if m.Core() || slices.Contains(names, m.Name()) {
			out = append(out, m)
		}
	}
	for _, n := range names {
		if !known[n] {
			return nil, fmt.Errorf("ENABLED_MODULES: unknown module %q", n)
		}
	}
	return out, nil
}

func Names(ms []Module) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Name()
	}
	return out
}
