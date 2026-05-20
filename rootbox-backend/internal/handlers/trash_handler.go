package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type TrashHandler struct {
	trash *services.TrashService
}

func NewTrashHandler(trash *services.TrashService) *TrashHandler {
	return &TrashHandler{trash: trash}
}

// List GET /trash
func (h *TrashHandler) List(c *fiber.Ctx) error {
	page := atoi(c.Query("page", "1"), 1)
	perPage := atoi(c.Query("per_page", "20"), 20)

	userID := middleware.GetUserID(c)
	items, total, err := h.trash.List(c.UserContext(), userID, page, perPage)
	if err != nil {
		return err
	}

	out := make([]fiber.Map, 0, len(items))
	for i := range items {
		f := items[i].File
		entry := fiber.Map{
			"id":             f.ID,
			"type":           "file",
			"filename":       f.Filename,
			"size":           f.Size,
			"mime_type":      f.MimeType,
			"deleted_at":     f.DeletedAt,
			"auto_delete_at": items[i].AutoDeleteAt,
		}
		if f.FolderID != nil {
			entry["original_folder_id"] = *f.FolderID
		}
		out = append(out, entry)
	}
	return utils.Paginated(c, out, page, perPage, total)
}

// Restore POST /trash/:id/restore
func (h *TrashHandler) Restore(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	file, err := h.trash.Restore(c.UserContext(), userID, fileID)
	if err != nil {
		return err
	}
	return utils.Success(c, "File restored", fileToMap(file))
}

// PermanentDelete DELETE /trash/:id
func (h *TrashHandler) PermanentDelete(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	if err := h.trash.PermanentDelete(c.UserContext(), userID, fileID); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// EmptyTrash DELETE /trash
func (h *TrashHandler) EmptyTrash(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)
	res, err := h.trash.EmptyTrash(c.UserContext(), userID)
	if err != nil {
		return err
	}
	return utils.Success(c, "Trash emptied", fiber.Map{
		"deleted_count": res.DeletedCount,
		"freed_space":   res.FreedSpace,
		"errors":        res.Errors,
	})
}
