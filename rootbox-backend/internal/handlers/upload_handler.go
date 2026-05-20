package handlers

import (
	"github.com/alfanzaid/rootbox-backend/internal/middleware"
	"github.com/alfanzaid/rootbox-backend/internal/services"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/internal/validators"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UploadHandler struct {
	upload *services.UploadService
}

func NewUploadHandler(upload *services.UploadService) *UploadHandler {
	return &UploadHandler{upload: upload}
}

// =============================================================================
// DTOs
// =============================================================================

type initUploadRequest struct {
	Filename  string  `json:"filename"   validate:"required,min=1,max=255"`
	Size      int64   `json:"size"       validate:"required,min=1"`
	MimeType  string  `json:"mime_type"  validate:"omitempty,max=100"`
	FolderID  *string `json:"folder_id"  validate:"omitempty,uuid"`
	ChunkSize int     `json:"chunk_size" validate:"required,min=1024"`
}

// =============================================================================
// Handlers
// =============================================================================

// Init POST /files/upload/init
func (h *UploadHandler) Init(c *fiber.Ctx) error {
	var req initUploadRequest
	if err := c.BodyParser(&req); err != nil {
		return apperrors.ErrBadRequest("invalid JSON body")
	}
	if err := validators.Validator().Struct(&req); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", "Validation failed").
			WithDetails(validators.FormatErrors(err))
	}

	var folderID *uuid.UUID
	if req.FolderID != nil {
		id, err := uuid.Parse(*req.FolderID)
		if err != nil {
			return apperrors.ErrBadRequest("invalid folder_id")
		}
		folderID = &id
	}

	userID := middleware.GetUserID(c)
	session, err := h.upload.InitUpload(c.UserContext(), services.InitUploadInput{
		UserID:    userID,
		FolderID:  folderID,
		Filename:  req.Filename,
		Size:      req.Size,
		MimeType:  req.MimeType,
		ChunkSize: req.ChunkSize,
	})
	if err != nil {
		return err
	}

	return utils.Created(c, "Upload session initialized", fiber.Map{
		"upload_id":    session.ID,
		"total_chunks": session.TotalChunks,
		"chunk_size":   session.ChunkSize,
		"expires_at":   session.ExpiresAt,
	})
}

// Chunk POST /files/upload/:id/chunk
func (h *UploadHandler) Chunk(c *fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid session id")
	}

	form, err := c.MultipartForm()
	if err != nil {
		return apperrors.ErrBadRequest("multipart form required")
	}

	chunks := form.File["chunk"]
	if len(chunks) == 0 {
		return apperrors.ErrBadRequest("chunk file is required")
	}

	chunkNumStr := ""
	if v := form.Value["chunk_number"]; len(v) > 0 {
		chunkNumStr = v[0]
	}
	if chunkNumStr == "" {
		return apperrors.ErrBadRequest("chunk_number is required")
	}
	chunkNum := atoi(chunkNumStr, -1)
	if chunkNum < 0 {
		return apperrors.ErrBadRequest("invalid chunk_number")
	}

	userID := middleware.GetUserID(c)
	session, err := h.upload.UploadChunk(c.UserContext(), services.UploadChunkInput{
		UserID:      userID,
		SessionID:   sessionID,
		ChunkNumber: chunkNum,
		Chunk:       chunks[0],
	})
	if err != nil {
		return err
	}

	return utils.Success(c, "", fiber.Map{
		"uploaded_chunks": len(session.UploadedChunks),
		"total_chunks":    session.TotalChunks,
	})
}

// Complete POST /files/upload/:id/complete
func (h *UploadHandler) Complete(c *fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid session id")
	}
	userID := middleware.GetUserID(c)
	file, err := h.upload.CompleteUpload(c.UserContext(), userID, sessionID)
	if err != nil {
		return err
	}
	return utils.Created(c, "Upload completed", fileToMap(file))
}

// Cancel DELETE /files/upload/:id
func (h *UploadHandler) Cancel(c *fiber.Ctx) error {
	sessionID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apperrors.ErrBadRequest("invalid session id")
	}
	userID := middleware.GetUserID(c)
	if err := h.upload.CancelUpload(c.UserContext(), userID, sessionID); err != nil {
		return err
	}
	return utils.NoContent(c)
}
