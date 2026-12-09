package catalog

import (
	"github.com/gofiber/fiber/v3"

	mw "pos/api/internal/middlewares"
	"pos/api/modules/catalog/internal/controllers"
)

const (
	PermProductsManage = "catalog.products.manage"
	PermPromosManage   = "catalog.promos.manage"
)

var permissions = map[string]string{
	PermProductsManage: "Create, edit and import products, categories and prices",
	PermPromosManage:   "Create and edit promos",
}

func registerRoutes(api fiber.Router, h *controllers.Controller, authn fiber.Handler) {
	r := api.Group("/catalog", authn)

	createProduct, updateProduct := h.ProductSavers()
	r.Get("/products", h.ListProducts)
	r.Get("/products/export", h.ExportProducts)
	r.Post("/products/import", mw.Require(PermProductsManage), h.ImportProducts)
	r.Post("/products", mw.Require(PermProductsManage), createProduct)
	r.Get("/products/:id", h.GetProduct)
	r.Put("/products/:id", mw.Require(PermProductsManage), updateProduct)
	r.Get("/products/:id/price-history", h.PriceHistory)
	r.Post("/labels", mw.BranchScope(), h.Labels)

	catList, catCreate, catUpdate := h.Categories()
	r.Get("/categories", catList)
	r.Post("/categories", mw.Require(PermProductsManage), catCreate)
	r.Put("/categories/:id", mw.Require(PermProductsManage), catUpdate)

	promoList, promoCreate, promoUpdate := h.Promos()
	r.Get("/promos", promoList)
	r.Post("/promos", mw.Require(PermPromosManage), promoCreate)
	r.Put("/promos/:id", mw.Require(PermPromosManage), promoUpdate)
}
