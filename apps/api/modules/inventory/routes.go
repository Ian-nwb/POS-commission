package inventory

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/inventory/internal/controllers"
	"pos/api/modules/inventory/internal/services"
)

const (
	PermStockIn         = "inventory.stock_in.create"
	PermAdjust          = "inventory.adjustments.create"
	PermApprove         = services.PermApprove
	PermCountsManage    = "inventory.counts.manage"
	PermCountsPost      = "inventory.counts.post"
	PermSuppliersManage = "inventory.suppliers.manage"
	PermSettingsManage  = "inventory.settings.manage"
	PermTransfers       = "inventory.transfers.manage"
	PermReports         = "inventory.reports.view"
)

var permissions = map[string]string{
	PermStockIn:         "Receive stock (stock in)",
	PermAdjust:          "Create stock adjustments",
	PermApprove:         "Approve adjustments above the approval limit",
	PermCountsManage:    "Start stock counts and enter counted quantities",
	PermCountsPost:      "Post stock counts (apply variances to stock)",
	PermSuppliersManage: "Create and edit suppliers",
	PermSettingsManage:  "Edit reorder levels, shelf locations, opening stock and inventory settings",
	PermTransfers:       "Create, dispatch and receive transfers between branches",
	PermReports:         "View inventory reports: shrinkage, count variances, movement, slow and fast movers, supplier costs",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/inventory", authn)

	// Company-wide.
	r.Get("/suppliers", h.Suppliers)
	r.Post("/suppliers", mw.Require(PermSuppliersManage), h.CreateSupplier)
	r.Put("/suppliers/:id", mw.Require(PermSuppliersManage), h.UpdateSupplier)
	r.Get("/settings", h.Settings)
	r.Put("/settings", mw.Require(PermSettingsManage), h.UpdateSettings)

	// Company-wide views, limited to the branches the user can access. Registered before the
	// branch-scoped group so its middleware doesn't run for them.
	r.Get("/valuation", h.Valuation)
	r.Get("/reports/:key", mw.Require(PermReports), h.Report)
	r.Get("/products/:product_id/branches", h.StockAcross)

	// Everything below is per branch.
	b := r.Group("", mw.BranchScope())

	b.Get("/stock", h.Stock)
	b.Get("/stock/export", h.ExportStock)
	b.Get("/stock/:product_id", h.StockItem)
	b.Put("/stock/:product_id", mw.Require(PermSettingsManage), h.UpdateStockSettings)
	b.Get("/stock/:product_id/ledger", h.Ledger)
	b.Get("/stock/:product_id/ledger/export", h.ExportLedger)
	b.Get("/stock/:product_id/costs", h.Costs)
	b.Get("/reorder", h.Reorder)
	b.Get("/reorder/export", h.ExportReorder)
	b.Post("/opening-stock", mw.Require(PermSettingsManage), h.ImportOpening)

	b.Get("/stock-ins", h.StockIns)
	b.Post("/stock-ins", mw.Require(PermStockIn), h.CreateStockIn)
	b.Get("/stock-ins/:id", h.StockIn)
	b.Get("/stock-ins/:id/pdf", h.StockInPDF)

	b.Get("/adjustments", h.Adjustments)
	b.Post("/adjustments", mw.Require(PermAdjust), h.CreateAdjustment)
	b.Get("/adjustments/:id", h.Adjustment)
	b.Get("/adjustments/:id/pdf", h.AdjustmentPDF)
	b.Post("/adjustments/:id/approve", mw.Require(PermApprove), h.ApproveAdjustment)
	b.Post("/adjustments/:id/reject", mw.Require(PermApprove), h.RejectAdjustment)

	b.Get("/counts", h.Counts)
	b.Post("/counts", mw.Require(PermCountsManage), h.CreateCount)
	b.Get("/counts/:id", h.Count)
	b.Put("/counts/:id/lines", mw.Require(PermCountsManage), h.SaveCounts)
	b.Post("/counts/:id/post", mw.Require(PermCountsPost), h.PostCount)
	b.Post("/counts/:id/cancel", mw.Require(PermCountsManage), h.CancelCount)
	b.Get("/counts/:id/sheet", h.CountSheet)
	b.Get("/counts/:id/variance", h.CountVariance)

	// Transfers are visible to both branches: the source creates and dispatches, the destination receives.
	b.Get("/transfers", h.Transfers)
	b.Post("/transfers", mw.Require(PermTransfers), h.CreateTransfer)
	b.Get("/transfers/:id", h.Transfer)
	b.Put("/transfers/:id", mw.Require(PermTransfers), h.UpdateTransfer)
	b.Post("/transfers/:id/dispatch", mw.Require(PermTransfers), h.DispatchTransfer)
	b.Post("/transfers/:id/receive", mw.Require(PermTransfers), h.ReceiveTransfer)
	b.Post("/transfers/:id/cancel", mw.Require(PermTransfers), h.CancelTransfer)
	b.Get("/transfers/:id/pdf", h.TransferPDF)
}
