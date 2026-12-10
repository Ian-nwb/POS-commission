package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"pos/api/internal/config"
	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/core/module"
	"pos/api/internal/database"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/catalog"
	"pos/api/modules/customers"
	custc "pos/api/modules/customers/contract"
	"pos/api/modules/iam"
	"pos/api/modules/inventory"
	invc "pos/api/modules/inventory/contract"
	"pos/api/modules/org"
	"pos/api/modules/possync"
	"pos/api/modules/reporting"
	"pos/api/modules/sales"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	var log *slog.Logger
	if cfg.Env == "development" {
		log = slog.New(slog.NewTextHandler(os.Stdout, nil))
	} else {
		log = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return err
	}
	defer func() { _ = db.Client.Disconnect(context.Background()) }()

	deps := module.Deps{Cfg: cfg, Log: log, DB: db, Bus: events.New(db, log), Audit: audit.New(db),
		Tokens: auth.NewTokens(cfg.JWTSecret, cfg.AccessTTL), Perms: auth.NewCatalog()}

	// Order matters: modules are seeded in this order, and each reads the contracts of those before it.
	orgMod := org.New(deps)
	iamMod := iam.New(deps, orgMod.Reader())
	catalogMod := catalog.New(deps, orgMod.Reader())
	inventoryMod := inventory.New(deps, catalogMod.Reader(), orgMod.Reader())
	salesMod := sales.New(deps, catalogMod.Reader(), orgMod.Reader(), iamMod.Reader())
	customersMod := customers.New(deps, orgMod.Reader())
	var accounts custc.Reader
	if len(cfg.EnabledModules) == 0 || slices.Contains(cfg.EnabledModules, "customers") {
		accounts = customersMod.Reader()
	}
	var stock invc.Reader
	if len(cfg.EnabledModules) == 0 || slices.Contains(cfg.EnabledModules, "inventory") {
		stock = inventoryMod.Reader()
	}
	reportingMod := reporting.New(deps, salesMod.Facts(), stock, catalogMod.Reader(), orgMod.Reader())
	modules, err := module.Enabled([]module.Module{
		orgMod,
		iamMod,
		catalogMod,
		inventoryMod,
		salesMod,
		customersMod,
		possync.New(deps, salesMod.Ingester(), catalogMod.Reader(), orgMod.Reader(), iamMod.Reader(), stock, accounts),
		reportingMod,
	}, cfg.EnabledModules)
	if err != nil {
		return err
	}
	names := module.Names(modules)
	for mod, needs := range map[string][]string{"inventory": {"catalog"}, "sales": {"catalog"}, "possync": {"sales", "catalog"}, "customers": {"sales"}, "reporting": {"sales", "catalog"}} {
		for _, n := range needs {
			if slices.Contains(names, mod) && !slices.Contains(names, n) {
				return errors.New("ENABLED_MODULES: " + mod + " needs " + n)
			}
		}
	}

	if err := deps.Audit.Indexes(ctx); err != nil {
		return err
	}
	if err := deps.Bus.Indexes(ctx); err != nil {
		return err
	}
	for _, m := range modules {
		if err := m.Indexes(ctx); err != nil {
			return err
		}
		if err := m.Seed(ctx); err != nil {
			return err
		}
		m.Subscribe(deps.Bus)
	}

	// rebuild-reports: project every sale and return into the report tables again, then exit.
	if len(os.Args) > 1 && os.Args[1] == "rebuild-reports" {
		if !slices.Contains(names, "reporting") {
			return errors.New("the reporting module is disabled")
		}
		start := time.Now()
		sales, returns, err := reportingMod.Rebuild(ctx)
		if err != nil {
			return err
		}
		log.Info("reports rebuilt", "sales", sales, "returns", returns, "took", time.Since(start).Round(time.Millisecond))
		return nil
	}

	app := fiber.New(fiber.Config{ErrorHandler: httpx.ErrorHandler(log), BodyLimit: 4 << 20, AppName: "pos-api"})
	app.Use(recover.New(), requestid.New(), helmet.New())
	if len(cfg.CORSOrigins) > 0 {
		app.Use(cors.New(cors.Config{AllowOrigins: cfg.CORSOrigins, AllowCredentials: true}))
	}
	app.Get("/healthz", func(c fiber.Ctx) error { return c.SendString("ok") })

	api := app.Group("/api/v1")
	api.Get("/meta", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"version": version, "modules": module.Names(modules)})
	})
	for _, m := range modules {
		m.Routes(api)
	}
	api.Use(func(c fiber.Ctx) error { return fiber.ErrNotFound })

	go deps.Bus.Run(ctx)
	for _, m := range modules {
		if r, ok := m.(module.Runner); ok {
			go r.Run(ctx)
		}
	}

	errc := make(chan error, 1)
	go func() { errc <- app.Listen(cfg.HTTPAddr, fiber.ListenConfig{DisableStartupMessage: true}) }()
	log.Info("api listening", "addr", cfg.HTTPAddr, "modules", module.Names(modules), "version", version)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return app.ShutdownWithContext(shutdown)
}
