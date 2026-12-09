package controllers

import (
	"github.com/gofiber/fiber/v3"

	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/reporting/internal/services"
)

type Controller struct{ svc *services.Service }

func New(svc *services.Service) *Controller { return &Controller{svc: svc} }

func (h *Controller) Report(c fiber.Ctx) error {
	key := c.Params("key")
	t, err := h.svc.Report(c.Context(), key, httpx.Report(c))
	if err != nil {
		return err
	}
	return export.SendReport(c, c.Query("format"), key, t)
}

func (h *Controller) Dashboard(c fiber.Ctx) error {
	v, err := h.svc.Dashboard(c.Context(), c.Query("branch"))
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) Cashiers(c fiber.Ctx) error {
	v, err := h.svc.Cashiers(c.Context(), c.Query("branch"))
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}
