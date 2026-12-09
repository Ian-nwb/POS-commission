package reporting

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/reporting/internal/controllers"
)

const PermView = "reporting.view"

var permissions = map[string]string{
	PermView: "View the dashboard and sales, profit and loss-prevention reports for their branches",
}

// Reports aren't branch-scoped by header: each takes ?branch= and covers every branch the user
// can access when it's empty.
func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/reporting", authn, mw.Require(PermView))
	r.Get("/dashboard", h.Dashboard)
	r.Get("/cashiers", h.Cashiers)
	r.Get("/reports/:key", h.Report)
}
