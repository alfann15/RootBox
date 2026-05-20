package services

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
)

const uploadSessionTTL = 24 * time.Hour

type UploadService struct {
	cfg       *config.Config
	sessions  *repositories.UploadSessionRepository
	files     *repositories.FileRepository
	folders   *repositories.FolderRepository
	storage   *storage.Storage
	thumbnail *ThumbnailService
}

func NewUploadService(
	cfg *config.Config,
	sessions *repositories.UploadSessionRepository,
	files *repositories.FileRepository,
	folders *repositories.FolderRepository,
	storage *storage.Storage,
	thumbnail *ThumbnailService,
) *UploadService {
	return &UploadService{
		cfg: cfg, sessions: sessions, files: files, folders: folders,
		storage: storage, thumbnail: thumbnail,
	}
}

// =============================================================================
// Init
// =============================================================================

type InitUploadInput struct {
	UserID    uuid.UUID
	FolderID  *uuid.UUID
	Filename  string
	Size      int64
	MimeType  string
	ChunkSize int
}

// InitUpload mulai chunked upload session.
func (s *UploadService) InitUpload(ctx context.Context, in InitUploadInput) (*models.UploadSession, error) {
	if in.Size <= 0 {
		return nil, apperrors.ErrBadRequest("size must be positive")
	}
	if in.Size > s.cfg.Storage.MaxFileSize {
		return nil, apperrors.New(413, "FILE_TOO_LARGE", "File exceeds maximum allowed size")
	}
	if in.ChunkSize < 1024 || in.ChunkSize > 100*1024*1024 {
		return nil, apperrors.ErrBadRequest("chunk_size must be between 1KB and 100MB")
	}

	// Validate folder
	if in.FolderID != nil {
		folder, err := s.folders.GetByID(ctx, in.UserID, *in.FolderID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Target folder not found")
			}
			return nil, err
		}
		if folder.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot upload to deleted folder")
		}
	}

	totalChunks := int((in.Size + int64(in.ChunkSize) - 1) / int64(in.ChunkSize))

	// Temp path: storage/users/{userID}/temp/{uuid}
	tempID := uuid.New()
	tempPath := filepath.ToSlash(filepath.Join(
		storage.UserTempDir(in.UserID),
		tempID.String(),
	))

	mimeType := in.MimeType
	session := &models.UploadSession{
		UserID:          in.UserID,
		FolderID:        in.FolderID,
		Filename:        utils.SanitizeFilename(in.Filename),
		Size:            in.Size,
		MimeType:        &mimeType,
		ChunkSize:       in.ChunkSize,
		TotalChunks:     totalChunks,
		UploadedChunks:  []int{},
		Status:          models.UploadStatusPending,
		StorageTempPath: tempPath,
		ExpiresAt:       time.Now().Add(uploadSessionTTL),
	}

	if err := s.sessions.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

// =============================================================================
// Upload Chunk
// =============================================================================

type UploadChunkInput struct {
	UserID      uuid.UUID
	SessionID   uuid.UUID
	ChunkNumber int
	Chunk       *multipart.FileHeader
}

// UploadChunk handle upload satu chunk.
// Chunk MUST diupload sequentially (number 0, 1, 2, ...) karena file di-append.
func (s *UploadService) UploadChunk(ctx context.Context, in UploadChunkInput) (*models.UploadSession, error) {
	session, err := s.sessions.GetByID(ctx, in.UserID, in.SessionID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if !session.IsActive() {
		return nil, apperrors.New(400, "UPLOAD_SESSION_INACTIVE", "Upload session is not active or has expired")
	}

	if in.ChunkNumber < 0 || in.ChunkNumber >= session.TotalChunks {
		return nil, apperrors.ErrBadRequest("chunk_number out of range")
	}

	// Sequential check: chunk N harus = jumlah chunk sebelumnya
	if in.ChunkNumber != session.UploadedChunkCount() {
		return nil, apperrors.New(400, "CHUNK_OUT_OF_ORDER",
			"Chunks must be uploaded sequentially")
	}

	// Append chunk ke temp file
	src, err := in.Chunk.Open()
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to open chunk")
	}
	defer src.Close()

	if _, err := s.storage.AppendChunk(session.StorageTempPath, src); err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to write chunk")
	}

	// Record chunk uploaded
	if err := s.sessions.AddChunk(ctx, session.ID, in.ChunkNumber); err != nil {
		return nil, err
	}

	// Reload session
	return s.sessions.GetByID(ctx, in.UserID, in.SessionID)
}

// =============================================================================
// Complete
// =============================================================================

// CompleteUpload finalize chunked upload: validasi semua chunk, move ke storage final, create file record.
func (s *UploadService) CompleteUpload(ctx context.Context, userID, sessionID uuid.UUID) (*models.File, error) {
	session, err := s.sessions.GetByID(ctx, userID, sessionID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if !session.IsComplete() {
		return nil, apperrors.New(400, "INCOMPLETE_UPLOAD",
			"Not all chunks have been uploaded")
	}

	// Validasi size
	tempInfo, err := s.storage.Stat(session.StorageTempPath)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to stat temp file")
	}
	if tempInfo.Size() != session.Size {
		return nil, apperrors.New(400, "SIZE_MISMATCH", "Uploaded size does not match declared size")
	}

	// Detect mime dari temp file (lebih akurat dari client-declared)
	tempFile, err := s.storage.Open(session.StorageTempPath)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to open temp")
	}
	mimeType, _, err := utils.DetectMimeFromReader(tempFile)
	tempFile.Close()
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to detect mime")
	}

	// Calculate checksum
	checksum, err := utils.CalculateChecksumFile(s.storageAbsPath(session.StorageTempPath))
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to calculate checksum")
	}

	// Resolve filename conflict
	finalName, err := s.resolveFilenameConflict(ctx, userID, session.FolderID, session.Filename)
	if err != nil {
		return nil, err
	}

	// Move temp to final
	ext := strings.ToLower(filepath.Ext(session.Filename))
	finalPath := storage.GenerateStoragePath(userID, ext)

	tempAbs, _ := s.storage.AbsPath(session.StorageTempPath)
	if _, err := s.storage.SaveFromPath(finalPath, tempAbs); err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to finalize file")
	}

	// Create file record
	file := &models.File{
		UserID:       userID,
		FolderID:     session.FolderID,
		Filename:     finalName,
		OriginalName: session.Filename,
		Size:         session.Size,
		MimeType:     mimeType,
		Extension:    optionalString(ext),
		Checksum:     checksum,
		StoragePath:  finalPath,
	}

	if err := s.files.Create(ctx, file); err != nil {
		_ = s.storage.Delete(finalPath)
		if errors.Is(err, repositories.ErrQuotaExceeded) {
			return nil, apperrors.New(413, "QUOTA_EXCEEDED", "Storage quota exceeded")
		}
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save file metadata")
	}

	// Mark session complete
	_ = s.sessions.UpdateStatus(ctx, sessionID, models.UploadStatusCompleted)

	// Generate thumbnail async (image & video)
	if (utils.IsImageMime(mimeType) || utils.IsVideoMime(mimeType)) && s.thumbnail != nil {
		s.thumbnail.GenerateAsync(file)
	}

	return file, nil
}

// =============================================================================
// Cancel
// =============================================================================

// CancelUpload batalkan upload session, hapus temp file.
func (s *UploadService) CancelUpload(ctx context.Context, userID, sessionID uuid.UUID) error {
	session, err := s.sessions.GetByID(ctx, userID, sessionID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	_ = s.storage.Delete(session.StorageTempPath)
	return s.sessions.Delete(ctx, sessionID)
}

func (s *UploadService) storageAbsPath(rel string) string {
	abs, _ := s.storage.AbsPath(rel)
	return abs
}

// resolveFilenameConflict reuse logic dari file_service via global function.
func (s *UploadService) resolveFilenameConflict(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, name string) (string, error) {
	exists, err := s.files.ExistsByNameInFolder(ctx, userID, folderID, name)
	if err != nil {
		return "", err
	}
	if !exists {
		return name, nil
	}
	base, ext := utils.FileNameAndExt(name)
	for i := 1; i < 1000; i++ {
		candidate := base + " (" + itoa(i) + ")" + ext
		exists, err := s.files.ExistsByNameInFolder(ctx, userID, folderID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return base + "_" + uuid.New().String()[:8] + ext, nil
}

// suppress unused imports
var _ io.Reader = nil
