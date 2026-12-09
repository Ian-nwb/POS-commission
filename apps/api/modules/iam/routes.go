package iam

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	mw "pos/api/internal/middlewares"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/iam/internal/controllers"
)

const (
	PermUsersView   = "iam.users.view"
	PermUsersManage = "iam.users.manage"
	PermRolesManage = "iam.roles.manage"
)

var permissions = map[string]string{
	PermUsersView:   "View users",
	PermUsersManage: "Create and edit users, reset passwords and PINs",
	PermRolesManage: "Create and edit roles",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/iam")

	a := r.Group("/auth")
	// Keyed on the username: behind Vercel and Render every request comes from a proxy address,
	// and a branch's PCs share one public IP anyway.
	a.Post("/login", limiter.New(limiter.Config{
		Max: 10, Expiration: time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			var in struct {
				Username string `json:"username"`
			}
			_ = json.Unmarshal(c.Body(), &in)
			return strings.ToLower(strings.TrimSpace(in.Username))
		},
		LimitReached: func(fiber.Ctx) error {
			return apperror.New(apperror.KindTooMany, "TOO_MANY_ATTEMPTS", "Too many sign-in attempts. Wait a minute and try again.")
		},
	}), h.Login)
	a.Post("/refresh", h.Refresh)
	a.Post("/logout", h.Logout)

	r.Get("/me", authn, h.Me)
	r.Post("/me/password", authn, h.ChangePassword)

	u := r.Group("/users", authn)
	u.Get("/", mw.Require(PermUsersView), h.ListUsers)
	u.Get("/export", mw.Require(PermUsersView), h.ExportUsers)
	u.Get("/:id", mw.Require(PermUsersView), h.GetUser)
	u.Post("/", mw.Require(PermUsersManage), h.CreateUser)
	u.Put("/:id", mw.Require(PermUsersManage), h.UpdateUser)
	u.Post("/:id/password", mw.Require(PermUsersManage), h.ResetPassword)
	u.Post("/:id/pin", mw.Require(PermUsersManage), h.SetPIN)

	r.Get("/permissions", authn, h.Permissions)
	ro := r.Group("/roles", authn)
	ro.Get("/", h.ListRoles)
	ro.Post("/", mw.Require(PermRolesManage), h.CreateRole)
	ro.Put("/:id", mw.Require(PermRolesManage), h.UpdateRole)
	ro.Delete("/:id", mw.Require(PermRolesManage), h.DeleteRole)
}
