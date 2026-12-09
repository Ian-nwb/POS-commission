package controllers

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/org/internal/dto"
	"pos/api/modules/org/internal/services"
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

func (h *Controller) GetCompany(c fiber.Ctx) error {
	v, err := h.svc.Company(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) UpdateCompany(c fiber.Ctx) error {
	var in dto.Company
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateCompany(c.Context(), in)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) ListBranches(c fiber.Ctx) error {
	v, err := h.svc.Branches(c.Context(), c.Query("status") == "all")
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

func (h *Controller) ExportBranches(c fiber.Ctx) error {
	t, err := h.svc.BranchesTable(c.Context())
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "branches", t)
}

func (h *Controller) CreateBranch(c fiber.Ctx) error {
	var in dto.BranchCreate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateBranch(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Controller) UpdateBranch(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.BranchUpdate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateBranch(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) ListRegisters(c fiber.Ctx) error {
	v, err := h.svc.Registers(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

func (h *Controller) CreateRegister(c fiber.Ctx) error {
	var in dto.Register
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateRegister(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Controller) UpdateRegister(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Register
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateRegister(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

// saver adapts the three settings collections, which share the create/update shape.
func saver[In any, Out any](save func(c fiber.Ctx, id *bson.ObjectID, in In) (Out, error)) (create, update fiber.Handler) {
	create = func(c fiber.Ctx) error {
		var in In
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		v, err := save(c, nil, in)
		if err != nil {
			return err
		}
		return c.Status(fiber.StatusCreated).JSON(v)
	}
	update = func(c fiber.Ctx) error {
		id, err := idParam(c)
		if err != nil {
			return err
		}
		var in In
		if err := httpx.Bind(c, &in); err != nil {
			return err
		}
		v, err := save(c, &id, in)
		if err != nil {
			return err
		}
		return c.JSON(v)
	}
	return
}

func lister[Out any](list func(c fiber.Ctx) ([]Out, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		v, err := list(c)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"data": v})
	}
}

func (h *Controller) PaymentMethods() (list, create, update fiber.Handler) {
	list = lister(func(c fiber.Ctx) ([]any, error) { return toAny(h.svc.PaymentMethods(c.Context())) })
	create, update = saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.PaymentMethod) (any, error) {
		return h.svc.SavePaymentMethod(c.Context(), id, in)
	})
	return
}

func (h *Controller) TaxRates() (list, create, update fiber.Handler) {
	list = lister(func(c fiber.Ctx) ([]any, error) { return toAny(h.svc.TaxRates(c.Context())) })
	create, update = saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.TaxRate) (any, error) {
		return h.svc.SaveTaxRate(c.Context(), id, in)
	})
	return
}

func (h *Controller) DiscountTypes() (list, create, update fiber.Handler) {
	list = lister(func(c fiber.Ctx) ([]any, error) { return toAny(h.svc.DiscountTypes(c.Context())) })
	create, update = saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.DiscountType) (any, error) {
		return h.svc.SaveDiscountType(c.Context(), id, in)
	})
	return
}

func toAny[T any](v []T, err error) ([]any, error) {
	out := make([]any, len(v))
	for i := range v {
		out[i] = v[i]
	}
	return out, err
}

// ---- Notifications ----

func (h *Controller) Notifications(c fiber.Ctx) error {
	v, err := h.svc.Notifications(c.Context(), httpx.Page(c), c.Query("unread") == "true")
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) UnreadCount(c fiber.Ctx) error {
	n, err := h.svc.UnreadCount(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"count": n})
}

func (h *Controller) MarkRead(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.svc.MarkRead(c.Context(), &id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Controller) MarkAllRead(c fiber.Ctx) error {
	if err := h.svc.MarkRead(c.Context(), nil); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
