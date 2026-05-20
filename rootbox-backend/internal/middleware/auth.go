package middleware

import (
	"strings"

	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// Context key untuk locals.
const (
	CtxUserID   = "user_id"
	CtxUsername = "username"
	CtxRole     = "role"
)

// AuthRequired adalah middleware yang memvalidasi JWT.
// Jika valid, set user_id, username, role ke c.Locals.
func AuthRequired(jwt *utils.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return apperrors.ErrUnauthorized
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return apperrors.New(401, "UNAUTHORIZED", "Authorization header must be 'Bearer <token>'")
		}

		claims, err := jwt.VerifyAccessToken(parts[1])
		if err != nil {
			return apperrors.ErrJWTInvalid
		}

		c.Locals(CtxUserID, claims.UserID)
		c.Locals(CtxUsername, claims.Username)
		c.Locals(CtxRole, claims.Role)

		return c.Next()
	}
}

// AdminOnly memastikan user adalah admin (harus dipakai setelah AuthRequired).
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role, _ := c.Locals(CtxRole).(string)
		if role != "admin" {
			return apperrors.ErrForbidden
		}
		return c.Next()
	}
}

// GetUserID extract user_id dari context. Panic jika tidak ada (harus dipakai
// pada route yang sudah pakai AuthRequired).
func GetUserID(c *fiber.Ctx) uuid.UUID {
	v := c.Locals(CtxUserID)
	if id, ok := v.(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}

// GetUsername extract username dari context.
func GetUsername(c *fiber.Ctx) string {
	v, _ := c.Locals(CtxUsername).(string)
	return v
}

// GetRole extract role dari context.
func GetRole(c *fiber.Ctx) string {
	v, _ := c.Locals(CtxRole).(string)
	return v
}
