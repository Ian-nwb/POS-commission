package inventory

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/inventory/internal/controllers"
	"pos/api/modules/inventory/internal/models"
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
	PermStockIn:         "Receive stock, and create purchase orders and supplier returns",
	PermAdjust:          "Create stock adjustments",
	PermApprove:         "Approve adjustments above the approval limit",
	PermCountsManage:    "Start stock counts and enter counted quantities",
	PermCountsPost:      "Post stock counts (apply variances to stock)",
	PermSuppliersManage: "Create and edit suppliers",
	PermSettingsManage:  "Edit reorder levels, shelf locations, opening stock and inventory settings",
	PermTransfers:       "Create, dispatch and receive transfers between branches",
	PermReports:         "View stock, costs, stock documents and inventory reports",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/inventory", authn)
	view := mw.Require(PermReports) // stock, documents and costs: not for cashiers

	// Company-wide.
	r.Get("/suppliers", view, h.Suppliers)
	r.Post("/suppliers", mw.Require(PermSuppliersManage), h.CreateSupplier)
	r.Put("/suppliers/:id", mw.Require(PermSuppliersManage), h.UpdateSupplier)
	r.Get("/settings", view, h.Settings)
	r.Put("/settings", mw.Require(PermSettingsManage), h.UpdateSettings)

	// Company-wide views, limited to the branches the user can access. Registered before the
	// branch-scoped group so its middleware doesn't run for them.
	r.Get("/valuation", view, h.Valuation)
	r.Get("/reports/:key", view, h.Report)
	r.Get("/products/:product_id/branches", view, h.StockAcross)

	// Everything below is per branch.
	b := r.Group("", mw.BranchScope())

	b.Get("/stock", view, h.Stock)
	b.Get("/stock/export", view, h.ExportStock)
	b.Get("/stock/:product_id", view, h.StockItem)
	b.Put("/stock/:product_id", mw.Require(PermSettingsManage), h.UpdateStockSettings)
	b.Get("/stock/:product_id/ledger", view, h.Ledger)
	b.Get("/stock/:product_id/ledger/export", view, h.ExportLedger)
	b.Get("/stock/:product_id/costs", view, h.Costs)
	b.Get("/reorder", view, h.Reorder)
	b.Get("/reorder/export", view, h.ExportReorder)
	b.Post("/opening-stock", mw.Require(PermSettingsManage), h.ImportOpening)

	b.Get("/stock-ins", view, h.StockIns)
	b.Post("/stock-ins", mw.Require(PermStockIn), h.CreateStockIn)
	b.Get("/stock-ins/:id", view, h.StockIn)
	b.Get("/stock-ins/:id/pdf", view, h.StockInPDF)

	// Purchase orders and supplier returns use the stock in permission: they are the two ends of receiving.
	b.Get("/purchase-orders", view, h.PurchaseOrders)
	b.Post("/purchase-orders", mw.Require(PermStockIn), h.CreatePurchaseOrder)
	b.Get("/purchase-orders/:id", view, h.PurchaseOrder)
	b.Put("/purchase-orders/:id", mw.Require(PermStockIn), h.UpdatePurchaseOrder)
	b.Post("/purchase-orders/:id/order", mw.Require(PermStockIn), h.PurchaseOrderStatus(models.StatusOrdered))
	b.Post("/purchase-orders/:id/cancel", mw.Require(PermStockIn), h.PurchaseOrderStatus(models.StatusCancelled))
	b.Get("/purchase-orders/:id/pdf", view, h.PurchaseOrderPDF)

	b.Get("/supplier-returns", view, h.SupplierReturns)
	b.Post("/supplier-returns", mw.Require(PermStockIn), h.CreateSupplierReturn)
	b.Get("/supplier-returns/:id", view, h.SupplierReturn)
	b.Get("/supplier-returns/:id/pdf", view, h.SupplierReturnPDF)

	b.Get("/adjustments", view, h.Adjustments)
	b.Post("/adjustments", mw.Require(PermAdjust), h.CreateAdjustment)
	b.Get("/adjustments/:id", view, h.Adjustment)
	b.Get("/adjustments/:id/pdf", view, h.AdjustmentPDF)
	b.Post("/adjustments/:id/approve", mw.Require(PermApprove), h.ApproveAdjustment)
	b.Post("/adjustments/:id/reject", mw.Require(PermApprove), h.RejectAdjustment)

	b.Get("/counts", view, h.Counts)
	b.Post("/counts", mw.Require(PermCountsManage), h.CreateCount)
	b.Get("/counts/:id", view, h.Count)
	b.Put("/counts/:id/lines", mw.Require(PermCountsManage), h.SaveCounts)
	b.Post("/counts/:id/post", mw.Require(PermCountsPost), h.PostCount)
	b.Post("/counts/:id/cancel", mw.Require(PermCountsManage), h.CancelCount)
	b.Get("/counts/:id/sheet", view, h.CountSheet)
	b.Get("/counts/:id/variance", view, h.CountVariance)

	// Transfers are visible to both branches: the source creates and dispatches, the destination receives.
	b.Get("/transfers", view, h.Transfers)
	b.Post("/transfers", mw.Require(PermTransfers), h.CreateTransfer)
	b.Get("/transfers/:id", view, h.Transfer)
	b.Put("/transfers/:id", mw.Require(PermTransfers), h.UpdateTransfer)
	b.Post("/transfers/:id/dispatch", mw.Require(PermTransfers), h.DispatchTransfer)
	b.Post("/transfers/:id/receive", mw.Require(PermTransfers), h.ReceiveTransfer)
	b.Post("/transfers/:id/cancel", mw.Require(PermTransfers), h.CancelTransfer)
	b.Get("/transfers/:id/pdf", view, h.TransferPDF)
}
