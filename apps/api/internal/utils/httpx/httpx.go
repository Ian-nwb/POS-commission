// Package httpx holds request/response helpers shared by every controller.
package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/report"
)

var validate = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if f.Anonymous && name == "" {
			return embedded
		}
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}()

// Bind parses the JSON body into dst and validates it.
func Bind(c fiber.Ctx, dst any) error {
	if err := c.Bind().Body(dst); err != nil {
		return apperror.BadRequest("INVALID_BODY", "Request body is not valid JSON.")
	}
	return Validate(dst)
}

// Validate runs struct validation and converts failures into a field-keyed error.
func Validate(v any) error {
	err := validate.Struct(v)
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err
	}
	fields := make(map[string]string, len(verrs))
	for _, fe := range verrs {
		fields[fieldPath(fe.Namespace())] = message(fe)
	}
	return apperror.Validation(fields)
}

const embedded = "~"

// fieldPath turns "UserCreate.~.receipt.paper_width" into "receipt.paper_width": the first
// segment is the root type and "~" marks embedded structs, which JSON flattens.
func fieldPath(ns string) string {
	segs := strings.Split(ns, ".")[1:]
	out := segs[:0]
	for _, seg := range segs {
		if seg != embedded {
			out = append(out, seg)
		}
	}
	return strings.Join(out, ".")
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required", "required_if":
		return "Required."
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Must be at least %s characters.", fe.Param())
		}
		return "Must be at least " + fe.Param() + "."
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Must be at most %s characters.", fe.Param())
		}
		return "Must be at most " + fe.Param() + "."
	case "len":
		return "Must be exactly " + fe.Param() + " characters."
	case "oneof":
		return "Must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ") + "."
	case "email":
		return "Must be a valid email address."
	case "mongodb":
		return "Must be a valid ID."
	case "timezone":
		return "Must be a valid timezone, e.g. Asia/Manila."
	case "iso4217":
		return "Must be a 3-letter currency code, e.g. PHP."
	case "numeric":
		return "Must contain digits only."
	case "alphanum":
		return "Letters and digits only."
	}
	return "Invalid value."
}

// Page reads ?page=&limit=&sort=&q=.
func Page(c fiber.Ctx) pagination.Params {
	return pagination.Params{
		Page:  fiber.Query[int](c, "page", 1),
		Limit: fiber.Query[int](c, "limit", 25),
		Sort:  c.Query("sort"),
		Q:     strings.TrimSpace(c.Query("q")),
	}.Normalize()
}

// Report reads the report filters: ?from=&to=&branch=&register=&cashier=&category=&group=&days=.
func Report(c fiber.Ctx) report.Query {
	return report.Query{From: c.Query("from"), To: c.Query("to"), Branch: c.Query("branch"), Register: c.Query("register"),
		Cashier: c.Query("cashier"), Category: c.Query("category"), Group: c.Query("group"), Days: fiber.Query[int](c, "days", 0)}
}

var statusOf = map[apperror.Kind]int{
	apperror.KindBadRequest:   fiber.StatusBadRequest,
	apperror.KindValidation:   fiber.StatusUnprocessableEntity,
	apperror.KindUnauthorized: fiber.StatusUnauthorized,
	apperror.KindForbidden:    fiber.StatusForbidden,
	apperror.KindNotFound:     fiber.StatusNotFound,
	apperror.KindConflict:     fiber.StatusConflict,
	apperror.KindTooMany:      fiber.StatusTooManyRequests,
}

// ErrorHandler renders every error as { "error": { code, message, fields } }.
func ErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var ae *apperror.Error
		if errors.As(err, &ae) {
			return c.Status(statusOf[ae.Kind]).JSON(fiber.Map{"error": ae})
		}
		var fe *fiber.Error
		if errors.As(err, &fe) {
			code := strings.ToUpper(strings.ReplaceAll(http.StatusText(fe.Code), " ", "_"))
			return c.Status(fe.Code).JSON(fiber.Map{"error": fiber.Map{"code": code, "message": fe.Message}})
		}
		log.Error("unhandled error", "err", err, "path", c.Path(), "method", c.Method(), "request_id", c.GetRespHeader(fiber.HeaderXRequestID))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fiber.Map{
			"code": "INTERNAL", "message": "The server could not complete the request. Try again; if it keeps failing, contact support.",
		}})
	}
}
