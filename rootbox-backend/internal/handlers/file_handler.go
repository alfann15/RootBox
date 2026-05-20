package handlers

import (
	"strconv"

	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FileHandler struct {
	files  *services.FileService
	upload *services.UploadService
}

func NewFileHandler(files *services.FileService, upload *services.UploadService) *FileHandler {
	return &FileHandler{files: files, upload: upload}
}

// =============================================================================
// DTOs
// =============================================================================

type renameFileRequest struct {
	Filename string `json:"filename" validate:"required,min=1,max=255"`
}

type moveFileRequest struct {
	FolderID *string `json:"folder_id" validate:"omitempty,uuid"`
}

type copyFileRequest struct {
	FolderID    *string `json:"folder_id"    validate:"omitempty,uuid"`
	NewFilename string  `json:"new_filename" validate:"omitempty,max=255"`
}

type bulkRequest struct {
	Action   string   `json:"action"   validate:"required,oneof=delete move"`
	FileIDs  []string `json:"file_ids" validate:"required,min=1,max=100,dive,uuid"`
	FolderID *string  `json:"folder_id" validate:"omitempty,uuid"`
}

// =============================================================================
// Upload (single)
// =============================================================================

// Upload POST /files/upload
func (h *FileHandler) Upload(c *fiber.Ctx) error {
	form, err := c.MultipartForm()
	if err != nil {
		return apperrors.ErrBadRequest("multipart form required")
	}

	files := form.File["file"]
	if len(files) == 0 {
		return apperrors.ErrBadRequest("file is required")
	}

	var folderID *uuid.UUID
	if folderIDs := form.Value["folder_id"]; len(folderIDs) > 0 && folderIDs[0] != "" {
		id, err := uuid.Parse(folderIDs[0])
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		folderID = &id
	}

	userID := middleware.GetUserID(c)
	file, err := h.files.Upload(c.UserContext(), services.UploadInput{
		UserID:   userID,
		FolderID: folderID,
		File:     files[0],
	})
	if err != nil {
		return err
	}
	return utils.Created(c, "File uploaded successfully", fileToMap(file))
}

// =============================================================================
// List & Get
// =============================================================================

// List GET /files?folder_id=...&page=...
func (h *FileHandler) List(c *fiber.Ctx) error {
	var folderID *uuid.UUID
	if v := c.Query("folder_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		folderID = &id
	}

	page := atoi(c.Query("page", "1"), 1)
	perPage := atoi(c.Query("per_page", "20"), 20)

	userID := middleware.GetUserID(c)
	files, total, err := h.files.List(c.UserContext(), services.ListFilesInput{
		UserID:   userID,
		FolderID: folderID,
		Sort:     c.Query("sort", "name"),
		Order:    c.Query("order", "asc"),
		Page:     page,
		PerPage:  perPage,
	})
	if err != nil {
		return err
	}

	mapped := make([]fiber.Map, 0, len(files))
	for i := range files {
		mapped = append(mapped, fileToMap(&files[i]))
	}
	return utils.Paginated(c, mapped, page, perPage, total)
}

// Get GET /files/:id
func (h *FileHandler) Get(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	file, err := h.files.GetByID(c.UserContext(), userID, fileID)
	if err != nil {
		return err
	}
	return utils.Success(c, "", fileToMap(file))
}

// =============================================================================
// Download / Preview / Thumbnail
// =============================================================================

// Download GET /files/:id/download
func (h *FileHandler) Download(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	file, abs, err := h.files.OpenForDownload(c.UserContext(), userID, fileID)
	if err != nil {
		return err
	}

	c.Set("Content-Type", file.MimeType)
	c.Attachment(file.Filename)
	return c.SendFile(abs, false)
}

// Preview GET /files/:id/preview
func (h *FileHandler) Preview(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	file, abs, err := h.files.OpenForDownload(c.UserContext(), userID, fileID)
	if err != nil {
		return err
	}

	c.Set("Content-Type", file.MimeType)
	c.Set("Content-Disposition", "inline; filename=\""+file.Filename+"\"")
	return c.SendFile(abs, false)
}

// Thumbnail GET /files/:id/thumbnail
func (h *FileHandler) Thumbnail(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	abs, err := h.files.OpenThumbnail(c.UserContext(), userID, fileID)
	if err != nil {
		return err
	}
	return c.SendFile(abs, false)
}

// =============================================================================
// Mutate
// =============================================================================

// Rename PATCH /files/:id
func (h *FileHandler) Rename(c *fiber.Ctx) error {
	var req renameFileRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	file, err := h.files.Rename(c.UserContext(), userID, fileID, req.Filename)
	if err != nil {
		return err
	}
	return utils.Success(c, "File renamed", fileToMap(file))
}

// Move POST /files/:id/move
func (h *FileHandler) Move(c *fiber.Ctx) error {
	var req moveFileRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}

	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}

	var newFolderID *uuid.UUID
	if req.FolderID != nil {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		newFolderID = &id
	}

	userID := middleware.GetUserID(c)
	file, err := h.files.Move(c.UserContext(), userID, fileID, newFolderID)
	if err != nil {
		return err
	}
	return utils.Success(c, "File moved", fileToMap(file))
}

// Copy POST /files/:id/copy
func (h *FileHandler) Copy(c *fiber.Ctx) error {
	var req copyFileRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}

	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}

	var newFolderID *uuid.UUID
	if req.FolderID != nil {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		newFolderID = &id
	}

	userID := middleware.GetUserID(c)
	file, err := h.files.Copy(c.UserContext(), userID, fileID, newFolderID, req.NewFilename)
	if err != nil {
		return err
	}
	return utils.Created(c, "File copied", fileToMap(file))
}

// Delete DELETE /files/:id (soft delete → trash)
func (h *FileHandler) Delete(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file id")
	}
	userID := middleware.GetUserID(c)
	if err := h.files.Delete(c.UserContext(), userID, fileID); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// =============================================================================
// Bulk
// =============================================================================

// Bulk POST /files/bulk
func (h *FileHandler) Bulk(c *fiber.Ctx) error {
	var req bulkRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	ids := make([]uuid.UUID, 0, len(req.FileIDs))
	for _, s := range req.FileIDs {
		id, err := uuid.Parse(s)
		if err != nil {
			return apperrors.ErrBadRequest("invalid uuid: " + s)
		}
		ids = append(ids, id)
	}

	userID := middleware.GetUserID(c)
	var result services.BulkResult
	switch req.Action {
	case "delete":
		result = h.files.BulkDelete(c.UserContext(), userID, ids)
	case "move":
		var folderID *uuid.UUID
		if req.FolderID != nil {
			id, err := uuid.Parse(*req.FolderID)
			if err != nil {
				return apperrors.ErrBadRequest("invalid folder_id")
			}
			folderID = &id
		}
		result = h.files.BulkMove(c.UserContext(), userID, ids, folderID)
	default:
		return apperrors.ErrBadRequest("unsupported action")
	}

	failed := make([]fiber.Map, 0, len(result.Failed))
	for _, f := range result.Failed {
		failed = append(failed, fiber.Map{"id": f.ID, "error": f.Error})
	}
	return utils.Success(c, "", fiber.Map{
		"succeeded": result.Succeeded,
		"failed":    failed,
	})
}

// =============================================================================
// Mappers
// =============================================================================

func fileToMap(f *models.File) fiber.Map {
	m := fiber.Map{
		"id":            f.ID,
		"filename":      f.Filename,
		"original_name": f.OriginalName,
		"size":          f.Size,
		"mime_type":     f.MimeType,
		"folder_id":     f.FolderID,
		"checksum":      f.Checksum,
		"has_thumbnail": f.HasThumbnail(),
		"created_at":    f.CreatedAt,
		"updated_at":    f.UpdatedAt,
	}
	if f.Extension != nil {
		m["extension"] = *f.Extension
	}
	if len(f.Metadata) > 0 {
		m["metadata"] = f.Metadata
	}
	return m
}

func atoi(s string, fallback int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
