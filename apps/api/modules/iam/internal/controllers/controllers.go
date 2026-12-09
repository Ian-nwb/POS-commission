package controllers

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/config"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/iam/internal/dto"
	"pos/api/modules/iam/internal/services"
)

const (
	refreshCookie = "pos_refresh"
	refreshPath   = "/api/v1/iam/auth"
)

type Controller struct {
	svc *services.Service
	cfg config.Config
}

func New(svc *services.Service, cfg config.Config) *Controller {
	return &Controller{svc: svc, cfg: cfg}
}

func idParam(c fiber.Ctx) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return id, apperror.NotFound("Record")
	}
	return id, nil
}

func (h *Controller) setRefresh(c fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: token, Path: refreshPath, HTTPOnly: true,
		Secure: h.cfg.CookieSecure, SameSite: fiber.CookieSameSiteStrictMode, Expires: time.Now().Add(h.cfg.RefreshTTL)})
}

func (h *Controller) clearRefresh(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: "", Path: refreshPath, HTTPOnly: true,
		Secure: h.cfg.CookieSecure, SameSite: fiber.CookieSameSiteStrictMode, Expires: time.Unix(0, 0)})
}

// ---- Auth ----

func (h *Controller) Login(c fiber.Ctx) error {
	var in dto.Login
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	sess, refresh, err := h.svc.Login(c.Context(), in, c.Get(fiber.HeaderUserAgent))
	if err != nil {
		return err
	}
	h.setRefresh(c, refresh)
	return c.JSON(sess)
}

func (h *Controller) Refresh(c fiber.Ctx) error {
	sess, refresh, err := h.svc.Refresh(c.Context(), c.Cookies(refreshCookie), c.Get(fiber.HeaderUserAgent))
	if err != nil {
		h.clearRefresh(c)
		return err
	}
	h.setRefresh(c, refresh)
	return c.JSON(sess)
}

func (h *Controller) Logout(c fiber.Ctx) error {
	err := h.svc.Logout(c.Context(), c.Cookies(refreshCookie))
	h.clearRefresh(c)
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Controller) Me(c fiber.Ctx) error {
	v, err := h.svc.Me(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) ChangePassword(c fiber.Ctx) error {
	var in dto.ChangePassword
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	if err := h.svc.ChangePassword(c.Context(), in); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ---- Users ----

func (h *Controller) ListUsers(c fiber.Ctx) error {
	v, err := h.svc.ListUsers(c.Context(), httpx.Page(c), c.Query("status"), c.Query("branch"))
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) ExportUsers(c fiber.Ctx) error {
	t, err := h.svc.UsersTable(c.Context(), httpx.Page(c), c.Query("status"))
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "users", t)
}

func (h *Controller) GetUser(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	u, err := h.svc.GetUser(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(dto.NewUserResponse(u))
}

func (h *Controller) CreateUser(c fiber.Ctx) error {
	var in dto.UserCreate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	u, err := h.svc.CreateUser(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(dto.NewUserResponse(u))
}

func (h *Controller) UpdateUser(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.UserUpdate
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	u, err := h.svc.UpdateUser(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(dto.NewUserResponse(u))
}

func (h *Controller) ResetPassword(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.ResetPassword
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	if err := h.svc.ResetPassword(c.Context(), id, in.Password); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Controller) SetPIN(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.SetPIN
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	if err := h.svc.SetPIN(c.Context(), id, in.PIN); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ---- Roles ----

func (h *Controller) Permissions(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"data": h.svc.Permissions()})
}

func (h *Controller) ListRoles(c fiber.Ctx) error {
	v, err := h.svc.Roles(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

func (h *Controller) CreateRole(c fiber.Ctx) error {
	var in dto.Role
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.CreateRole(c.Context(), in)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(v)
}

func (h *Controller) UpdateRole(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	var in dto.Role
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	v, err := h.svc.UpdateRole(c.Context(), id, in)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) DeleteRole(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	if err := h.svc.DeleteRole(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
