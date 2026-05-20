package utils

import "github.com/gofiber/fiber/v2"

// APIResponse adalah format standar response untuk semua endpoint.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// APIError detail error untuk response.
type APIError struct {
	Code    string      `json:"code"`
	Details interface{} `json:"details,omitempty"`
}

// Success mengirim response sukses dengan status 200.
func Success(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created mengirim response sukses dengan status 201.
func Created(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// NoContent mengirim response 204.
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Error mengirim response error dengan status & code custom.
func Error(c *fiber.Ctx, status int, code, message string, details ...interface{}) error {
	apiErr := &APIError{Code: code}
	if len(details) > 0 {
		apiErr.Details = details[0]
	}
	return c.Status(status).JSON(APIResponse{
		Success: false,
		Message: message,
		Error:   apiErr,
	})
}

// Paginated mengirim response dengan meta pagination.
func Paginated(c *fiber.Ctx, data interface{}, page, perPage, total int) error {
	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}

	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Success: true,
		Data:    data,
		Meta: fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}
