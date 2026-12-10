package customers

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/customers/internal/controllers"
)

const (
	PermView     = "customers.view"
	PermManage   = "customers.manage"
	PermPayments = "customers.payments.record"
)

var permissions = map[string]string{
	PermView:     "View customer accounts, balances and statements",
	PermManage:   "Create and edit customer accounts and credit limits",
	PermPayments: "Record payments received on customer accounts",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	// Customers are company-wide; a payment is recorded in the branch that received it.
	r := api.Group("/customers", authn)
	r.Get("", mw.Require(PermView), h.Customers)
	r.Post("", mw.Require(PermManage), h.Create)
	r.Get("/:id", mw.Require(PermView), h.Customer)
	r.Put("/:id", mw.Require(PermManage), h.Update)
	r.Get("/:id/entries", mw.Require(PermView), h.Entries)
	r.Get("/:id/statement", mw.Require(PermView), h.Statement)
	r.Post("/:id/payments", mw.Require(PermPayments), mw.BranchScope(), h.RecordPayment)
}
