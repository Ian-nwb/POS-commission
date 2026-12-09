package controllers

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/httpx"
	"pos/api/modules/catalog/internal/dto"
	"pos/api/modules/catalog/internal/services"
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

// saver builds create and update handlers for a save(id, in) service method.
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

func (h *Controller) Categories() (list, create, update fiber.Handler) {
	list = func(c fiber.Ctx) error {
		v, err := h.svc.Categories(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"data": v})
	}
	create, update = saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.Category) (any, error) {
		return h.svc.SaveCategory(c.Context(), id, in)
	})
	return
}

func (h *Controller) Promos() (list, create, update fiber.Handler) {
	list = func(c fiber.Ctx) error {
		v, err := h.svc.Promos(c.Context())
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"data": v})
	}
	create, update = saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.Promo) (any, error) {
		return h.svc.SavePromo(c.Context(), id, in)
	})
	return
}

func (h *Controller) ProductSavers() (create, update fiber.Handler) {
	return saver(func(c fiber.Ctx, id *bson.ObjectID, in dto.Product) (any, error) {
		return h.svc.SaveProduct(c.Context(), id, in)
	})
}

func productQuery(c fiber.Ctx) dto.ProductQuery {
	q := dto.ProductQuery{CategoryID: c.Query("category_id"), Status: c.Query("status"), TrackStock: c.Query("track_stock") == "true"}
	if ids := c.Query("ids"); ids != "" {
		q.IDs = strings.Split(ids, ",")
	}
	return q
}

func (h *Controller) ListProducts(c fiber.Ctx) error {
	v, err := h.svc.Products(c.Context(), httpx.Page(c), productQuery(c))
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) GetProduct(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.Product(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) PriceHistory(c fiber.Ctx) error {
	id, err := idParam(c)
	if err != nil {
		return err
	}
	v, err := h.svc.PriceHistory(c.Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": v})
}

func (h *Controller) ExportProducts(c fiber.Ctx) error {
	t, err := h.svc.ProductsTable(c.Context(), httpx.Page(c).Q, productQuery(c))
	if err != nil {
		return err
	}
	return export.Send(c, c.Query("format"), "products", t)
}

func (h *Controller) ImportProducts(c fiber.Ctx) error {
	fh, err := c.FormFile("file")
	if err != nil {
		return apperror.Field("file", "Choose a CSV file to upload.")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()
	v, err := h.svc.ImportProducts(c.Context(), f)
	if err != nil {
		return err
	}
	return c.JSON(v)
}

func (h *Controller) Labels(c fiber.Ctx) error {
	var in dto.LabelRequest
	if err := httpx.Bind(c, &in); err != nil {
		return err
	}
	pdf, err := h.svc.Labels(c.Context(), in)
	if err != nil {
		return err
	}
	c.Attachment("labels.pdf")
	c.Set(fiber.HeaderContentType, "application/pdf")
	return c.Send(pdf)
}
