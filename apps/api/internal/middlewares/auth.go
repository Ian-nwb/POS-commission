package middlewares

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
)

// BranchHeader selects the branch a request operates on.
const BranchHeader = "X-Branch-ID"

// Authenticate requires a valid bearer access token and puts the principal on the request context.
func Authenticate(tokens *auth.Tokens) fiber.Handler {
	return func(c fiber.Ctx) error {
		h := c.Get(fiber.HeaderAuthorization)
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok || token == "" {
			return apperror.Unauthorized("Sign in to continue.")
		}
		p, err := tokens.Parse(token)
		if err != nil {
			return apperror.New(apperror.KindUnauthorized, "TOKEN_INVALID", "Your session has expired. Sign in again.")
		}
		c.SetContext(auth.WithPrincipal(c.Context(), p))
		return c.Next()
	}
}

// Require allows the request only if the principal holds perm.
func Require(perm string) fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := auth.FromContext(c.Context())
		if !ok {
			return apperror.Unauthorized("Sign in to continue.")
		}
		if !p.Has(perm) {
			return apperror.Forbidden("You don't have permission to do this.")
		}
		return c.Next()
	}
}

// BranchScope requires the X-Branch-ID header and checks the principal may access that branch.
func BranchScope() fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Get(BranchHeader)
		if _, err := bson.ObjectIDFromHex(id); err != nil {
			return apperror.BadRequest("BRANCH_REQUIRED", "Select a branch first.")
		}
		p, ok := auth.FromContext(c.Context())
		if !ok {
			return apperror.Unauthorized("Sign in to continue.")
		}
		if !p.CanAccessBranch(id) {
			return apperror.Forbidden("You don't have access to this branch.")
		}
		c.SetContext(auth.WithBranch(c.Context(), id))
		return c.Next()
	}
}
