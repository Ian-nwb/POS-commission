package org

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/org/internal/controllers"
)

const (
	PermSettingsManage  = "org.settings.manage"
	PermBranchesManage  = "org.branches.manage"
	PermRegistersManage = "org.registers.manage"
)

var permissions = map[string]string{
	PermSettingsManage:  "Edit company, tax, payment and discount settings",
	PermBranchesManage:  "Create and edit branches",
	PermRegistersManage: "Create and edit registers",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/org", authn)

	r.Get("/company", h.GetCompany)
	r.Put("/company", mw.Require(PermSettingsManage), h.UpdateCompany)

	r.Get("/notifications", h.Notifications)
	r.Get("/notifications/unread", h.UnreadCount)
	r.Post("/notifications/read", h.MarkAllRead)
	r.Post("/notifications/:id/read", h.MarkRead)

	r.Get("/branches", h.ListBranches)
	r.Get("/branches/export", h.ExportBranches)
	r.Post("/branches", mw.Require(PermBranchesManage), h.CreateBranch)
	r.Put("/branches/:id", mw.Require(PermBranchesManage), h.UpdateBranch)

	reg := r.Group("/registers", mw.BranchScope())
	reg.Get("/", h.ListRegisters)
	reg.Post("/", mw.Require(PermRegistersManage), h.CreateRegister)
	reg.Put("/:id", mw.Require(PermRegistersManage), h.UpdateRegister)

	for path, hs := range map[string]func() (fiber.Handler, fiber.Handler, fiber.Handler){
		"/payment-methods": h.PaymentMethods,
		"/tax-rates":       h.TaxRates,
		"/discount-types":  h.DiscountTypes,
	} {
		list, create, update := hs()
		r.Get(path, list)
		r.Post(path, mw.Require(PermSettingsManage), create)
		r.Put(path+"/:id", mw.Require(PermSettingsManage), update)
	}
}
