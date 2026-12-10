package controllers

import (
	"io"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/services"
)

type Controller struct{ svc *services.Service }

func New(svc *services.Service) *Controller { return &Controller{svc: svc} }

func idParam(c fiber.Ctx) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return id, apperror.NotFound("Record")
	}
	return id, nil
}

func ok(c fiber.Ctx, v any, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func created(c fiber.Ctx, v any, err error) error {
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(v)
}

func data(c fiber.Ctx, v any, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

// pdf sends a single document (always PDF).
func pdf(c fiber.Ctx, name string, t export.Table, err error) error {
	if err != nil {
		return err
	}
	return export.Send(c, "pdf", name, t)
}

func upload(c fiber.Ctx) (io.ReadCloser, error) {
	fh, err := c.FormFile("file")
	if err != nil {
		return nil, apperror.Field("file", "Choose a CSV file to upload.")
	}
	return fh.Open()
}

// ---- Stock ----

func stockQuery(c fiber.Ctx) services.StockQuery {
	return services.StockQuery{CategoryID: c.Query("category_id"), Filter: c.Query("filter")}
}

func (h *Controller) Stock(c fiber.Ctx) error {
	v, err := h.svc.Stock(c.Context(), httpx.Page(c), stockQuery(c))
	return ok(c, v, err)
}

func (h *Controller) ExportStock(c fiber.Ctx) error {
	t, err := h.svc.StockTable(c.Context(), httpx.Page(c).Q, stockQuery(c))
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "stock", t)
}

func (h *Controller) StockItem(c fiber.Ctx) error {
	v, err := h.svc.StockItem(c.Context(), c.Params("product_id"))
	return ok(c, v, err)
}

func (h *Controller) UpdateStockSettings(c fiber.Ctx) error {
	var in dto.StockSettings
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateStockSettings(c.Context(), c.Params("product_id"), in)
	return ok(c, v, err)
}

func (h *Controller) Ledger(c fiber.Ctx) error {
	v, err := h.svc.Ledger(c.Context(), c.Params("product_id"), httpx.Page(c))
	return ok(c, v, err)
}

func (h *Controller) ExportLedger(c fiber.Ctx) error {
	t, err := h.svc.LedgerTable(c.Context(), c.Params("product_id"))
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "stock-card", t)
}

func (h *Controller) Costs(c fiber.Ctx) error {
	v, err := h.svc.Costs(c.Context(), c.Params("product_id"))
	return data(c, v, err)
}

func (h *Controller) Reorder(c fiber.Ctx) error {
	v, err := h.svc.Reorder(c.Context())
	return data(c, v, err)
}

func (h *Controller) ExportReorder(c fiber.Ctx) error {
	t, err := h.svc.ReorderTable(c.Context())
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "reorder-list", t)
}

func (h *Controller) ImportOpening(c fiber.Ctx) error {
	f, err := upload(c)
	if err != nil {
		return err
	}
	defer f.Close()
	v, err := h.svc.ImportOpening(c.Context(), f)
	return ok(c, v, err)
}

// ---- Suppliers ----

func (h *Controller) Suppliers(c fiber.Ctx) error {
	v, err := h.svc.Suppliers(c.Context(), httpx.Page(c).Q)
	return data(c, v, err)
}

func (h *Controller) CreateSupplier(c fiber.Ctx) error {
	var in dto.Supplier
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.SaveSupplier(c.Context(), nil, in)
	return created(c, v, err)
}

func (h *Controller) UpdateSupplier(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Supplier
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.SaveSupplier(c.Context(), &id, in)
	return ok(c, v, err)
}

// ---- Settings ----

func (h *Controller) Settings(c fiber.Ctx) error {
	v, err := h.svc.Settings(c.Context())
	return ok(c, v, err)
}

func (h *Controller) UpdateSettings(c fiber.Ctx) error {
	var in dto.Settings
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateSettings(c.Context(), in)
	return ok(c, v, err)
}

// ---- Stock in ----

func (h *Controller) StockIns(c fiber.Ctx) error {
	v, err := h.svc.StockIns(c.Context(), httpx.Page(c))
	return ok(c, v, err)
}

func (h *Controller) StockIn(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.StockIn(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreateStockIn(c fiber.Ctx) error {
	var in dto.StockIn
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateStockIn(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) StockInPDF(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.StockInTable(c.Context(), id)
	return pdf(c, "stock-in", t, err)
}

// ---- Purchase orders ----

func (h *Controller) PurchaseOrders(c fiber.Ctx) error {
	v, err := h.svc.PurchaseOrders(c.Context(), httpx.Page(c), c.Query("status"))
	return ok(c, v, err)
}

func (h *Controller) PurchaseOrder(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.PurchaseOrder(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreatePurchaseOrder(c fiber.Ctx) error {
	var in dto.PurchaseOrder
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreatePurchaseOrder(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) UpdatePurchaseOrder(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.PurchaseOrder
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdatePurchaseOrder(c.Context(), id, in)
	return ok(c, v, err)
}

// PurchaseOrderStatus returns a handler that moves an order to status (ordered or cancelled).
func (h *Controller) PurchaseOrderStatus(status string) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := idParam(c)
		if err != nil {
			return err
		}
		v, err := h.svc.SetPurchaseOrderStatus(c.Context(), id, status)
		return ok(c, v, err)
	}
}

func (h *Controller) PurchaseOrderPDF(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.PurchaseOrderTable(c.Context(), id)
	return pdf(c, "purchase-order", t, err)
}

// ---- Supplier returns ----

func (h *Controller) SupplierReturns(c fiber.Ctx) error {
	v, err := h.svc.SupplierReturns(c.Context(), httpx.Page(c))
	return ok(c, v, err)
}

func (h *Controller) SupplierReturn(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.SupplierReturn(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreateSupplierReturn(c fiber.Ctx) error {
	var in dto.SupplierReturn
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateSupplierReturn(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) SupplierReturnPDF(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.SupplierReturnTable(c.Context(), id)
	return pdf(c, "supplier-return", t, err)
}

// ---- Adjustments ----

func (h *Controller) Adjustments(c fiber.Ctx) error {
	v, err := h.svc.Adjustments(c.Context(), httpx.Page(c), c.Query("status"))
	return ok(c, v, err)
}

func (h *Controller) Adjustment(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Adjustment(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreateAdjustment(c fiber.Ctx) error {
	var in dto.Adjustment
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateAdjustment(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) ApproveAdjustment(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Decide(c.Context(), id, true, "")
	return ok(c, v, err)
}

func (h *Controller) RejectAdjustment(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Reject
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.Decide(c.Context(), id, false, in.Reason)
	return ok(c, v, err)
}

func (h *Controller) AdjustmentPDF(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.AdjustmentTable(c.Context(), id)
	return pdf(c, "adjustment", t, err)
}

// ---- Counts ----

func (h *Controller) Counts(c fiber.Ctx) error {
	v, err := h.svc.Counts(c.Context(), httpx.Page(c), c.Query("status"))
	return ok(c, v, err)
}

func (h *Controller) Count(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Count(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreateCount(c fiber.Ctx) error {
	var in dto.CountCreate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateCount(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) SaveCounts(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.CountEntries
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.SaveCounts(c.Context(), id, in)
	return ok(c, v, err)
}

func (h *Controller) PostCount(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.PostCount(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CancelCount(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.svc.CancelCount(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Controller) CountSheet(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.CountSheet(c.Context(), id)
	return pdf(c, "count-sheet", t, err)
}

func (h *Controller) CountVariance(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.VarianceTable(c.Context(), id)
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "variance", t)
}

// ---- Transfers ----

func (h *Controller) Transfers(c fiber.Ctx) error {
	v, err := h.svc.Transfers(c.Context(), httpx.Page(c), c.Query("direction"), c.Query("status"))
	return ok(c, v, err)
}

func (h *Controller) Transfer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Transfer(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) CreateTransfer(c fiber.Ctx) error {
	var in dto.Transfer
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateTransfer(c.Context(), in)
	return created(c, v, err)
}

func (h *Controller) UpdateTransfer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Transfer
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateTransfer(c.Context(), id, in)
	return ok(c, v, err)
}

func (h *Controller) DispatchTransfer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.DispatchTransfer(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) ReceiveTransfer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Receive
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.ReceiveTransfer(c.Context(), id, in)
	return ok(c, v, err)
}

func (h *Controller) CancelTransfer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.CancelTransfer(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) TransferPDF(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.TransferTable(c.Context(), id)
	return pdf(c, "transfer", t, err)
}

// ---- Company-wide ----

func (h *Controller) Valuation(c fiber.Ctx) error {
	v, err := h.svc.Valuation(c.Context())
	return data(c, v, err)
}

func (h *Controller) StockAcross(c fiber.Ctx) error {
	v, err := h.svc.StockAcross(c.Context(), c.Params("product_id"))
	return data(c, v, err)
}

func (h *Controller) Report(c fiber.Ctx) error {
	key := c.Params("key")
	t, err := h.svc.Report(c.Context(), key, httpx.Report(c))
	if err != nil {
		return err
	}
	return export.SendReport(c, c.Query("format"), key, t)
}
