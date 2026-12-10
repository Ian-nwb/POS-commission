package controllers

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/customers/internal/dto"
	"pos/api/modules/customers/internal/services"
)

type Controller struct{ svc *services.Service }

func New(svc *services.Service) *Controller { return &Controller{svc: svc} }

func idParam(c fiber.Ctx) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return id, apperror.NotFound("Customer")
	}
	return id, nil
}

func reply(c fiber.Ctx, status int, v any, err error) error {
	if err != nil {
		return err
	}
	return c.Status(status).JSON(v)
}

func (h *Controller) Customers(c fiber.Ctx) error {
	v, err := h.svc.Customers(c.Context(), httpx.Page(c), c.Query("owing") == "true")
	return reply(c, fiber.StatusOK, v, err)
}

func (h *Controller) Customer(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Customer(c.Context(), id)
	return reply(c, fiber.StatusOK, v, err)
}

func (h *Controller) Create(c fiber.Ctx) error {
	var in dto.Customer
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.SaveCustomer(c.Context(), nil, in)
	return reply(c, fiber.StatusCreated, v, err)
}

func (h *Controller) Update(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Customer
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.SaveCustomer(c.Context(), &id, in)
	return reply(c, fiber.StatusOK, v, err)
}

func (h *Controller) Entries(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Entries(c.Context(), id, httpx.Page(c))
	return reply(c, fiber.StatusOK, v, err)
}

func (h *Controller) RecordPayment(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Payment
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.RecordPayment(c.Context(), id, in)
	return reply(c, fiber.StatusCreated, v, err)
}

func (h *Controller) Statement(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	t, err := h.svc.StatementTable(c.Context(), id)
	if err != nil {
		return err
	}
	return export.Send(c, "pdf", "statement", t)
}
