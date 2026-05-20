package middleware

import (
	"errors"

	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// ErrorHandler adalah custom error handler untuk Fiber.
// Mengubah semua error menjadi format APIResponse standar.
func ErrorHandler(c *fiber.Ctx, err error) error {
	// 1. AppError (custom)
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		// Log internal errors di server side
		if appErr.Status >= 500 {
			utils.Logger().Error("internal error",
				zap.String("path", c.Path()),
				zap.String("method", c.Method()),
				zap.Error(appErr.Cause),
			)
		}
		if appErr.Details != nil {
			return utils.Error(c, appErr.Status, appErr.Code, appErr.Message, appErr.Details)
		}
		return utils.Error(c, appErr.Status, appErr.Code, appErr.Message)
	}

	// 2. Fiber's built-in error
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code := fiberErr.Code
		message := fiberErr.Message
		errCode := "ERROR"
		switch code {
		case fiber.StatusNotFound:
			errCode = "NOT_FOUND"
		case fiber.StatusUnauthorized:
			errCode = "UNAUTHORIZED"
		case fiber.StatusForbidden:
			errCode = "FORBIDDEN"
		case fiber.StatusBadRequest:
			errCode = "BAD_REQUEST"
		case fiber.StatusMethodNotAllowed:
			errCode = "METHOD_NOT_ALLOWED"
		case fiber.StatusRequestTimeout:
			errCode = "REQUEST_TIMEOUT"
		case fiber.StatusTooManyRequests:
			errCode = "RATE_LIMIT_EXCEEDED"
		case fiber.StatusRequestEntityTooLarge:
			errCode = "PAYLOAD_TOO_LARGE"
		}
		return utils.Error(c, code, errCode, message)
	}

	// 3. Unknown / generic error → 500
	utils.Logger().Error("unhandled error",
		zap.String("path", c.Path()),
		zap.String("method", c.Method()),
		zap.Error(err),
	)
	return utils.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}
