package controllers

import (
	"io"
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/possync/internal/dto"
	"pos/api/modules/possync/internal/models"
	"pos/api/modules/possync/internal/services"
)

type Controller struct{ svc *services.Service }

func New(svc *services.Service) *Controller { return &Controller{svc: svc} }

const deviceKey = "possync.device"

// DeviceAuth authenticates a register by its device token: "Authorization: Device <token>".
func (h *Controller) DeviceAuth(c fiber.Ctx) error {
	token, ok := strings.CutPrefix(c.Get(fiber.HeaderAuthorization), "Device ")
	if !ok {
		token = ""
	}
	d, err := h.svc.Authenticate(c.Context(), strings.TrimSpace(token))
	if err != nil {
		return err
	}
	c.Locals(deviceKey, d)
	return c.Next()
}

func device(c fiber.Ctx) models.Device { return c.Locals(deviceKey).(models.Device) }

func ok(c fiber.Ctx, v any, err error) error {
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) Push(c fiber.Ctx) error {
	var in dto.Push
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.Push(c.Context(), device(c), in)
	return ok(c, v, err)
}

func (h *Controller) Changes(c fiber.Ctx) error {
	v, err := h.svc.Changes(c.Context(), device(c), c.Query("cursor"))
	return ok(c, v, err)
}

func (h *Controller) Registers(c fiber.Ctx) error {
	v, err := h.svc.Registers(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

func (h *Controller) RegisterDevice(c fiber.Ctx) error {
	var in dto.DeviceCreate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.RegisterDevice(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Controller) RevokeDevice(c fiber.Ctx) error {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return apperror.NotFound("Device")
	}
	v, err := h.svc.RevokeDevice(c.Context(), id)
	return ok(c, v, err)
}

func (h *Controller) Import(c fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return apperror.Field("file", "Choose the export file downloaded from the register.")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 32<<20))
	if err != nil {
		return err
	}
	v, err := h.svc.Import(c.Context(), b)
	return ok(c, v, err)
}
