package possync

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/possync/internal/controllers"
)

const PermDevices = "possync.devices.manage"

var permissions = map[string]string{
	PermDevices: "Set up and revoke counter PCs, see register sync status, import emergency exports",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/possync")

	// Registers, authenticated by their device token.
	r.Post("/push", h.DeviceAuth, h.Push)
	r.Get("/changes", h.DeviceAuth, h.Changes)

	// Back office.
	b := r.Group("", authn, mw.BranchScope(), mw.Require(PermDevices))
	b.Get("/registers", h.Registers)
	b.Post("/devices", h.RegisterDevice)
	b.Post("/devices/:id/revoke", h.RevokeDevice)
	b.Post("/import", h.Import)
}
