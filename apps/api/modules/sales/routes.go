package sales

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/sales/internal/controllers"
	"pos/api/modules/sales/internal/services"
)

const (
	PermView         = "sales.view"
	PermExceptions   = "sales.exceptions.manage"
	PermSettings     = "sales.settings.manage"
	PermSell         = services.PermSell
	PermVoid         = services.PermVoid
	PermReturn       = services.PermReturn
	PermDiscount     = services.PermDiscount
	PermOverride     = services.PermOverride
	PermShiftApprove = services.PermShiftApprove
)

var permissions = map[string]string{
	PermView:         "View sales, shifts, readings, end-of-day summaries and the approvals log",
	PermExceptions:   "Review and resolve sync exceptions",
	PermSettings:     "Edit sales settings",
	PermSell:         "Sell on the POS: open and close shifts, ring up sales, cash in and out",
	PermVoid:         "Approve voids on the POS",
	PermReturn:       "Approve returns and exchanges on the POS",
	PermDiscount:     "Approve discounts that need a manager on the POS",
	PermOverride:     "Override prices on the POS",
	PermShiftApprove: "Sign off a cash over/short above the limit at shift close",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/sales", authn)
	r.Get("/settings", h.Settings)
	r.Put("/settings", mw.Require(PermSettings), h.UpdateSettings)

	// Cash reports take ?branch= and cover every branch the user can access when it's empty.
	r.Get("/reports/:key", mw.Require(PermView), h.Report)

	b := r.Group("", mw.BranchScope())
	b.Get("/sales", mw.Require(PermView), h.Sales)
	b.Get("/sales/export", mw.Require(PermView), h.ExportSales)
	b.Get("/sales/:id", mw.Require(PermView), h.Sale)
	b.Get("/sales/:id/receipt", mw.Require(PermView), h.Receipt)
	b.Get("/shifts", mw.Require(PermView), h.Shifts)
	b.Get("/shifts/:id", mw.Require(PermView), h.Shift)
	b.Get("/shifts/:id/reading", mw.Require(PermView), h.Reading)
	b.Get("/day-summary", mw.Require(PermView), h.DaySummary)
	b.Get("/day-summary/pdf", mw.Require(PermView), h.DaySummaryPDF)
	b.Get("/approvals", mw.Require(PermView), h.Approvals)
	b.Get("/approvals/export", mw.Require(PermView), h.ExportApprovals)
	b.Get("/exceptions", mw.Require(PermExceptions), h.Exceptions)
	b.Post("/exceptions/:id/resolve", mw.Require(PermExceptions), h.ResolveException)
}
