package middleware

import (
	"strconv"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// AuthRateLimit rate limit untuk endpoint auth (per IP).
// Default 5 req/min. Gunakan untuk login, register, forgot-password.
func AuthRateLimit(perMinute int) fiber.Handler {
	if perMinute <= 0 {
		perMinute = 5
	}
	return limiter.New(limiter.Config{
		Max:        perMinute,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "auth:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return apperrors.ErrRateLimit
		},
	})
}

// GeneralRateLimit rate limit untuk API general (per user jika authenticated, else IP).
// Default 100 req/min.
func GeneralRateLimit(perMinute int) fiber.Handler {
	if perMinute <= 0 {
		perMinute = 100
	}
	return limiter.New(limiter.Config{
		Max:        perMinute,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Prefer user_id jika ada (post-auth)
			if uid, ok := c.Locals(CtxUserID).(interface{ String() string }); ok && uid != nil {
				return "user:" + uid.String()
			}
			return "ip:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return apperrors.ErrRateLimit
		},
		// Skip limit untuk public health check
		Next: func(c *fiber.Ctx) bool {
			return c.Path() == "/health" || c.Path() == "/ping"
		},
	})
}

// Used to expose retry-after metadata. Helper to format header value.
func retryAfterValue(d time.Duration) string {
	return strconv.Itoa(int(d.Seconds()))
}

var _ = retryAfterValue // keep helper available
