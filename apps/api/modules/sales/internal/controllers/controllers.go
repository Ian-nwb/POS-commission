package controllers

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/services"
)

type Controller struct{ svc *services.Service }

func New(svc *services.Service) *Controller { return &Controller{svc: svc} }

func ok(c fiber.Ctx, v any, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func send(c fiber.Ctx, format, name string, t export.Table, err error) error {
	if err != nil {
		return err
	}
	return export.Send(c, format, name, t)
}

func saleQuery(c fiber.Ctx) dto.SaleQuery {
	return dto.SaleQuery{From: c.Query("from"), To: c.Query("to"), RegisterID: c.Query("register_id"),
		CashierID: c.Query("cashier_id"), Status: c.Query("status"), Flagged: c.Query("flagged") == "true"}
}

func (h *Controller) Sales(c fiber.Ctx) error {
	v, err := h.svc.Sales(c.Context(), httpx.Page(c), saleQuery(c))
	return ok(c, v, err)
}

func (h *Controller) ExportSales(c fiber.Ctx) error {
	t, err := h.svc.SalesTable(c.Context(), httpx.Page(c).Q, saleQuery(c))
	return send(c, c.Query("format"), "sales", t, err)
}

func (h *Controller) Sale(c fiber.Ctx) error {
	v, err := h.svc.Sale(c.Context(), c.Params("id"))
	return ok(c, v, err)
}

func (h *Controller) Receipt(c fiber.Ctx) error {
	t, err := h.svc.ReceiptTable(c.Context(), c.Params("id"))
	return send(c, "pdf", "receipt", t, err)
}

func (h *Controller) Shifts(c fiber.Ctx) error {
	v, err := h.svc.Shifts(c.Context(), httpx.Page(c), c.Query("status"), c.Query("register_id"), c.Query("from"), c.Query("to"))
	return ok(c, v, err)
}

func (h *Controller) Shift(c fiber.Ctx) error {
	v, err := h.svc.Shift(c.Context(), c.Params("id"))
	return ok(c, v, err)
}

func (h *Controller) Reading(c fiber.Ctx) error {
	t, err := h.svc.ReadingTable(c.Context(), c.Params("id"))
	return send(c, "pdf", "reading", t, err)
}

func (h *Controller) DaySummary(c fiber.Ctx) error {
	v, err := h.svc.DaySummary(c.Context(), c.Query("date"))
	return ok(c, v, err)
}

func (h *Controller) DaySummaryPDF(c fiber.Ctx) error {
	t, err := h.svc.DaySummaryTable(c.Context(), c.Query("date"))
	return send(c, "pdf", "end-of-day-"+c.Query("date"), t, err)
}

func (h *Controller) Approvals(c fiber.Ctx) error {
	v, err := h.svc.Approvals(c.Context(), httpx.Page(c), c.Query("action"), c.Query("from"), c.Query("to"))
	return ok(c, v, err)
}

func (h *Controller) ExportApprovals(c fiber.Ctx) error {
	t, err := h.svc.ApprovalsTable(c.Context(), httpx.Page(c).Q, c.Query("action"), c.Query("from"), c.Query("to"))
	return send(c, c.Query("format"), "approvals", t, err)
}

func (h *Controller) Exceptions(c fiber.Ctx) error {
	v, err := h.svc.Exceptions(c.Context(), httpx.Page(c), c.Query("status"), c.Query("code"))
	return ok(c, v, err)
}

func (h *Controller) ResolveException(c fiber.Ctx) error {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return apperror.NotFound("Sync exception")
	}
	var in dto.Resolve
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.ResolveException(c.Context(), id, in)
	return ok(c, v, err)
}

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

func (h *Controller) Report(c fiber.Ctx) error {
	key := c.Params("key")
	t, err := h.svc.Report(c.Context(), key, httpx.Report(c))
	if err != nil {
		return err
	}
	return export.SendReport(c, c.Query("format"), key, t)
}
