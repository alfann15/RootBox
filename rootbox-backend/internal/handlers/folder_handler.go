package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FolderHandler struct {
	folders *services.FolderService
}

func NewFolderHandler(folders *services.FolderService) *FolderHandler {
	return &FolderHandler{folders: folders}
}

// =============================================================================
// DTOs
// =============================================================================

type createFolderRequest struct {
	Name     string  `json:"name"      validate:"required,min=1,max=255"`
	ParentID *string `json:"parent_id" validate:"omitempty,uuid"`
}

type renameFolderRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

type moveFolderRequest struct {
	ParentID *string `json:"parent_id" validate:"omitempty,uuid"`
}

// =============================================================================
// Handlers
// =============================================================================

// Create POST /folders
func (h *FolderHandler) Create(c *fiber.Ctx) error {
	var req createFolderRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	var parentID *uuid.UUID
	if req.ParentID != nil {
		id, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid parent_id")
		}
		parentID = &id
	}

	userID := middleware.GetUserID(c)
	folder, err := h.folders.Create(c.UserContext(), userID, req.Name, parentID)
	if err != nil {
		return err
	}

	return utils.Created(c, "Folder created", folderToMap(folder))
}

// GetByID GET /folders/:id (return contents)
func (h *FolderHandler) GetContents(c *fiber.Ctx) error {
	userID := middleware.GetUserID(c)

	var folderID *uuid.UUID
	idStr := c.Params("id")
	if idStr != "" && idStr != "root" {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder id")
		}
		folderID = &id
	}

	sort := c.Query("sort", "name")
	order := c.Query("order", "asc")
	page := atoi(c.Query("page", "1"), 1)
	perPage := atoi(c.Query("per_page", "50"), 50)
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	contents, err := h.folders.GetContents(c.UserContext(), userID, folderID, sort, order, perPage, offset)
	if err != nil {
		return err
	}

	subfolders := make([]fiber.Map, 0, len(contents.Subfolders))
	for i := range contents.Subfolders {
		subfolders = append(subfolders, folderToMap(&contents.Subfolders[i]))
	}
	files := make([]fiber.Map, 0, len(contents.Files))
	for i := range contents.Files {
		files = append(files, fileToMap(&contents.Files[i]))
	}

	resp := fiber.Map{
		"subfolders": subfolders,
		"files":      files,
	}
	if contents.Folder != nil {
		resp["folder"] = folderToMap(contents.Folder)
		breadcrumb := []fiber.Map{{"id": nil, "name": "Home"}}
		for i := range contents.Breadcrumb {
			breadcrumb = append(breadcrumb, fiber.Map{
				"id":   contents.Breadcrumb[i].ID,
				"name": contents.Breadcrumb[i].Name,
			})
		}
		resp["breadcrumb"] = breadcrumb
	} else {
		resp["folder"] = nil
		resp["breadcrumb"] = []fiber.Map{{"id": nil, "name": "Home"}}
	}
	resp["pagination"] = fiber.Map{
		"page":     page,
		"per_page": perPage,
		"total":    contents.Total,
	}

	return utils.Success(c, "", resp)
}

// ListRoot GET /folders (list root folders)
func (h *FolderHandler) ListRoot(c *fiber.Ctx) error {
	// Sama dengan GetContents tapi tanpa folder_id (root)
	c.Params("id", "")
	return h.GetContents(c)
}

// Rename PATCH /folders/:id
func (h *FolderHandler) Rename(c *fiber.Ctx) error {
	var req renameFolderRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	folderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid folder id")
	}

	userID := middleware.GetUserID(c)
	folder, err := h.folders.Rename(c.UserContext(), userID, folderID, req.Name)
	if err != nil {
		return err
	}
	return utils.Success(c, "Folder renamed", folderToMap(folder))
}

// Move POST /folders/:id/move
func (h *FolderHandler) Move(c *fiber.Ctx) error {
	var req moveFolderRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}

	folderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid folder id")
	}

	var newParentID *uuid.UUID
	if req.ParentID != nil {
		id, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid parent_id")
		}
		newParentID = &id
	}

	userID := middleware.GetUserID(c)
	folder, err := h.folders.Move(c.UserContext(), userID, folderID, newParentID)
	if err != nil {
		return err
	}
	return utils.Success(c, "Folder moved", folderToMap(folder))
}

// Delete DELETE /folders/:id
func (h *FolderHandler) Delete(c *fiber.Ctx) error {
	folderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid folder id")
	}
	userID := middleware.GetUserID(c)
	if err := h.folders.Delete(c.UserContext(), userID, folderID); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// =============================================================================
// Mappers
// =============================================================================

func folderToMap(f *models.Folder) fiber.Map {
	m := fiber.Map{
		"id":         f.ID,
		"name":       f.Name,
		"parent_id":  f.ParentID,
		"path":       f.Path,
		"created_at": f.CreatedAt,
		"updated_at": f.UpdatedAt,
	}
	if f.FilesCount != nil {
		m["files_count"] = *f.FilesCount
	}
	if f.SubfoldersCount != nil {
		m["subfolders_count"] = *f.SubfoldersCount
	}
	return m
}
