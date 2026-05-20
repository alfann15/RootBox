package handlers

import (
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ShareHandler struct {
	shares  *services.ShareService
	files   *services.FileService
	baseURL string
}

func NewShareHandler(shares *services.ShareService, files *services.FileService, baseURL string) *ShareHandler {
	return &ShareHandler{shares: shares, files: files, baseURL: baseURL}
}

// =============================================================================
// DTOs
// =============================================================================

type createShareRequest struct {
	FileID           *string `json:"file_id"             validate:"omitempty,uuid"`
	FolderID         *string `json:"folder_id"           validate:"omitempty,uuid"`
	IsPublic         bool    `json:"is_public"`
	Password         string  `json:"password"            validate:"omitempty,min=4,max=72"`
	ExpiresAt        *string `json:"expires_at"          validate:"omitempty"`
	Permission       string  `json:"permission"          validate:"omitempty,oneof=view download edit"`
	SharedWithUserID *string `json:"shared_with_user_id" validate:"omitempty,uuid"`
}

type updateShareRequest struct {
	ExpiresAt  *string `json:"expires_at"  validate:"omitempty"`
	Password   *string `json:"password"`
	Permission *string `json:"permission" validate:"omitempty,oneof=view download edit"`
}

type verifyPasswordRequest struct {
	Password string `json:"password" validate:"required,min=1"`
}

// =============================================================================
// Authenticated Handlers
// =============================================================================

func (h *ShareHandler) Create(c *fiber.Ctx) error {
	var req createShareRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	var fileID, folderID *uuid.UUID
	if req.FileID != nil {
		id, err := uuid.Parse(*req.FileID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid file_id")
		}
		fileID = &id
	}
	if req.FolderID != nil {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		folderID = &id
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return apperrors.ErrBadRequest("expires_at must be ISO 8601")
		}
		if t.Before(time.Now()) {
			return apperrors.ErrBadRequest("expires_at must be in the future")
		}
		expiresAt = &t
	}

	var sharedWithID *uuid.UUID
	if req.SharedWithUserID != nil {
		id, err := uuid.Parse(*req.SharedWithUserID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid shared_with_user_id")
		}
		sharedWithID = &id
	}

	userID := middleware.GetUserID(c)
	share, err := h.shares.Create(c.UserContext(), services.CreateShareInput{
		UserID:           userID,
		FileID:           fileID,
		FolderID:         folderID,
		IsPublic:         req.IsPublic,
		Password:         req.Password,
		ExpiresAt:        expiresAt,
		Permission:       req.Permission,
		SharedWithUserID: sharedWithID,
	})
	if err != nil {
		return err
	}

	return utils.Created(c, "Share created", h.shareToMap(share))
}

func (h *ShareHandler) List(c *fiber.Ctx) error {
	page := atoi(c.Query("page", "1"), 1)
	perPage := atoi(c.Query("per_page", "20"), 20)
	userID := middleware.GetUserID(c)
	shares, total, err := h.shares.List(c.UserContext(), userID, page, perPage)
	if err != nil {
		return err
	}
	out := make([]fiber.Map, 0, len(shares))
	for i := range shares {
		out = append(out, h.shareToMap(&shares[i]))
	}
	return utils.Paginated(c, out, page, perPage, total)
}

func (h *ShareHandler) Update(c *fiber.Ctx) error {
	var req updateShareRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}
	shareID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid share id")
	}
	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return apperrors.ErrBadRequest("expires_at must be ISO 8601")
		}
		expiresAt = &t
	}
	userID := middleware.GetUserID(c)
	if err := h.shares.Update(c.UserContext(), services.UpdateShareInput{
		UserID:     userID,
		ShareID:    shareID,
		ExpiresAt:  expiresAt,
		Password:   req.Password,
		Permission: req.Permission,
	}); err != nil {
		return err
	}
	return utils.Success(c, "Share updated", nil)
}

func (h *ShareHandler) Revoke(c *fiber.Ctx) error {
	shareID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid share id")
	}
	userID := middleware.GetUserID(c)
	if err := h.shares.Revoke(c.UserContext(), userID, shareID); err != nil {
		return err
	}
	return utils.NoContent(c)
}

// =============================================================================
// Public Handlers (no auth)
// =============================================================================

// PublicGet GET /s/:token
// Untuk file share: return file info.
// Untuk folder share: return folder info + contents (subfolders & files).
func (h *ShareHandler) PublicGet(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return apperrors.ErrBadRequest("token required")
	}

	password := c.Query("password")
	if password == "" {
		password = c.Get("X-Share-Password")
	}

	info, err := h.shares.AccessByToken(c.UserContext(), token, password)
	if err != nil {
		return err
	}

	resp := fiber.Map{
		"type":              "file", // default
		"permission":        info.Share.Permission,
		"requires_password": info.Share.HasPassword(),
		"is_public":         info.Share.IsPublic,
		"expires_at":        info.Share.ExpiresAt,
		"view_count":        info.Share.ViewCount,
		"shared_by":         info.Owner.FullName,
	}

	if info.Share.IsFile() {
		resp["file"] = fiber.Map{
			"id":            info.File.ID,
			"filename":      info.File.Filename,
			"size":          info.File.Size,
			"mime_type":     info.File.MimeType,
			"has_thumbnail": info.File.HasThumbnail(),
		}
	}

	if info.Share.IsFolder() {
		resp["type"] = "folder"
		resp["folder"] = fiber.Map{
			"id":   info.Folder.ID,
			"name": info.Folder.Name,
		}
		// Sertakan contents (root folder)
		contents, _, err := h.shares.ListSharedFolderContents(c.UserContext(), token, password, nil)
		if err != nil {
			return err
		}
		resp["contents"] = serializeFolderContents(contents)
	}

	return utils.Success(c, "", resp)
}

// PublicListFolder GET /s/:token/folder/:id
// Browse subfolder dalam folder share.
func (h *ShareHandler) PublicListFolder(c *fiber.Ctx) error {
	token := c.Params("token")
	password := c.Query("password")
	if password == "" {
		password = c.Get("X-Share-Password")
	}

	folderID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid folder id")
	}

	contents, rootFolder, err := h.shares.ListSharedFolderContents(c.UserContext(), token, password, &folderID)
	if err != nil {
		return err
	}

	return utils.Success(c, "", fiber.Map{
		"folder":      fiber.Map{"id": contents.Folder.ID, "name": contents.Folder.Name},
		"root_folder": fiber.Map{"id": rootFolder.ID, "name": rootFolder.Name},
		"contents":    serializeFolderContents(contents),
	})
}

func (h *ShareHandler) PublicVerifyPassword(c *fiber.Ctx) error {
	var req verifyPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed")
	}
	token := c.Params("token")
	if _, err := h.shares.AccessByToken(c.UserContext(), token, req.Password); err != nil {
		return err
	}
	return utils.Success(c, "Password correct", nil)
}

// PublicDownload GET /s/:token/download[?file_id=xxx]
// File ID required untuk folder share, optional untuk file share.
func (h *ShareHandler) PublicDownload(c *fiber.Ctx) error {
	token := c.Params("token")
	password := c.Query("password")
	if password == "" {
		password = c.Get("X-Share-Password")
	}

	var fileID *uuid.UUID
	if fid := c.Query("file_id"); fid != "" {
		id, err := uuid.Parse(fid)
		if err != nil {
			return apperrors.ErrBadRequest("invalid file_id")
		}
		fileID = &id
	}

	file, err := h.shares.AccessForDownload(c.UserContext(), token, password, fileID)
	if err != nil {
		return err
	}

	_, absPath, err := h.files.OpenForDownload(c.UserContext(), file.UserID, file.ID)
	if err != nil {
		return err
	}
	c.Set("Content-Type", file.MimeType)
	c.Attachment(file.Filename)
	return c.SendFile(absPath, false)
}

// PublicPreview GET /s/:token/preview[?file_id=xxx]
func (h *ShareHandler) PublicPreview(c *fiber.Ctx) error {
	token := c.Params("token")
	password := c.Query("password")
	if password == "" {
		password = c.Get("X-Share-Password")
	}

	var fileID *uuid.UUID
	if fid := c.Query("file_id"); fid != "" {
		id, err := uuid.Parse(fid)
		if err != nil {
			return apperrors.ErrBadRequest("invalid file_id")
		}
		fileID = &id
	}

	file, err := h.shares.AccessForPreview(c.UserContext(), token, password, fileID)
	if err != nil {
		return err
	}

	_, absPath, err := h.files.OpenForDownload(c.UserContext(), file.UserID, file.ID)
	if err != nil {
		return err
	}
	c.Set("Content-Type", file.MimeType)
	c.Set("Content-Disposition", "inline; filename=\""+file.Filename+"\"")
	return c.SendFile(absPath, false)
}

// PublicThumbnail GET /s/:token/thumbnail/:file_id
// Thumbnail untuk file dalam shared folder (gak butuh auth).
func (h *ShareHandler) PublicThumbnail(c *fiber.Ctx) error {
	token := c.Params("token")
	password := c.Query("password")
	if password == "" {
		password = c.Get("X-Share-Password")
	}

	fileID, err := uuid.Parse(c.Params("file_id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid file_id")
	}

	file, err := h.shares.AccessForPreview(c.UserContext(), token, password, &fileID)
	if err != nil {
		return err
	}

	if !file.HasThumbnail() {
		return apperrors.New(404, "THUMBNAIL_NOT_AVAILABLE", "Thumbnail not available")
	}

	abs, err := h.files.OpenThumbnail(c.UserContext(), file.UserID, file.ID)
	if err != nil {
		return err
	}
	return c.SendFile(abs, false)
}

// =============================================================================
// Mappers
// =============================================================================

func (h *ShareHandler) shareToMap(s *models.Share) fiber.Map {
	m := fiber.Map{
		"id":             s.ID,
		"token":          s.Token,
		"url":            h.baseURL + "/s/" + s.Token,
		"is_public":      s.IsPublic,
		"has_password":   s.HasPassword(),
		"permission":     s.Permission,
		"expires_at":     s.ExpiresAt,
		"view_count":     s.ViewCount,
		"download_count": s.DownloadCount,
		"created_at":     s.CreatedAt,
	}
	if s.IsFile() {
		m["type"] = "file"
		m["file_id"] = *s.FileID
	}
	if s.IsFolder() {
		m["type"] = "folder"
		m["folder_id"] = *s.FolderID
	}
	return m
}

func serializeFolderContents(c *services.FolderContents) fiber.Map {
	subfolders := make([]fiber.Map, 0, len(c.Subfolders))
	for i := range c.Subfolders {
		f := c.Subfolders[i]
		subfolders = append(subfolders, fiber.Map{
			"id":               f.ID,
			"name":             f.Name,
			"files_count":      f.FilesCount,
			"subfolders_count": f.SubfoldersCount,
		})
	}
	files := make([]fiber.Map, 0, len(c.Files))
	for i := range c.Files {
		f := c.Files[i]
		files = append(files, fiber.Map{
			"id":            f.ID,
			"filename":      f.Filename,
			"size":          f.Size,
			"mime_type":     f.MimeType,
			"has_thumbnail": f.HasThumbnail(),
			"created_at":    f.CreatedAt,
		})
	}
	return fiber.Map{"subfolders": subfolders, "files": files}
}
