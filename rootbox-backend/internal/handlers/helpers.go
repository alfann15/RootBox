package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// getUserIDPtr ambil user ID dari context, return pointer (nil jika tidak ada).
func getUserIDPtr(c *fiber.Ctx) *uuid.UUID {
	id := middleware.GetUserID(c)
	if id == uuid.Nil {
		return nil
	}
	return &id
}
