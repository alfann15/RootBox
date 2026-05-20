package services

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
)

type FileService struct {
	cfg       *config.Config
	files     *repositories.FileRepository
	folders   *repositories.FolderRepository
	storage   *storage.Storage
	thumbnail *ThumbnailService
}

func NewFileService(
	cfg *config.Config,
	files *repositories.FileRepository,
	folders *repositories.FolderRepository,
	storage *storage.Storage,
	thumbnail *ThumbnailService,
) *FileService {
	return &FileService{
		cfg: cfg, files: files, folders: folders,
		storage: storage, thumbnail: thumbnail,
	}
}

// =============================================================================
// Upload
// =============================================================================

type UploadInput struct {
	UserID   uuid.UUID
	FolderID *uuid.UUID
	File     *multipart.FileHeader
}

// Upload single file. Validasi quota, simpan ke disk, insert DB, generate thumbnail async.
func (s *FileService) Upload(ctx context.Context, in UploadInput) (*models.File, error) {
	// Validate folder ownership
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

	// Validate file size
	if in.File.Size > s.cfg.Storage.MaxFileSize {
		return nil, apperrors.New(413, "FILE_TOO_LARGE", "File exceeds maximum allowed size")
	}
	if in.File.Size <= 0 {
		return nil, apperrors.ErrBadRequest("empty file not allowed")
	}

	// Open uploaded file
	src, err := in.File.Open()
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to open uploaded file")
	}
	defer src.Close()

	// Sanitize filename
	originalName := utils.SanitizeFilename(in.File.Filename)
	finalName, err := s.resolveFilenameConflict(ctx, in.UserID, in.FolderID, originalName)
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(originalName))
	storagePath := storage.GenerateStoragePath(in.UserID, ext)

	// Detect mime + buffer first 512 bytes
	mimeType, head, err := utils.DetectMimeFromReader(src)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to detect mime")
	}

	// Combine head + rest, save to storage, calculate checksum simultaneously
	combined := io.MultiReader(strings.NewReader(string(head)), src)

	// Save to storage (will reach the end of reader)
	written, err := s.storage.Save(storagePath, combined)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save file")
	}

	// Calculate checksum from saved file
	checksum, err := utils.CalculateChecksumFile(s.storageAbsPath(storagePath))
	if err != nil {
		_ = s.storage.Delete(storagePath)
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to calculate checksum")
	}

	// Create DB record
	file := &models.File{
		UserID:       in.UserID,
		FolderID:     in.FolderID,
		Filename:     finalName,
		OriginalName: originalName,
		Size:         written,
		MimeType:     mimeType,
		Extension:    optionalString(ext),
		Checksum:     checksum,
		StoragePath:  storagePath,
	}

	if err := s.files.Create(ctx, file); err != nil {
		_ = s.storage.Delete(storagePath)
		if errors.Is(err, repositories.ErrQuotaExceeded) {
			return nil, apperrors.New(413, "QUOTA_EXCEEDED", "Storage quota exceeded")
		}
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save file metadata")
	}

	// Generate thumbnail async (untuk image & video)
	if (utils.IsImageMime(mimeType) || utils.IsVideoMime(mimeType)) && s.thumbnail != nil {
		s.thumbnail.GenerateAsync(file)
	}

	return file, nil
}

// =============================================================================
// Read operations
// =============================================================================

// GetByID return file metadata setelah validasi ownership.
func (s *FileService) GetByID(ctx context.Context, userID, fileID uuid.UUID) (*models.File, error) {
	file, err := s.files.GetByID(ctx, userID, fileID, false)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return file, nil
}

// OpenForDownload return absolute path & file metadata (untuk Fiber SendFile).
func (s *FileService) OpenForDownload(ctx context.Context, userID, fileID uuid.UUID) (*models.File, string, error) {
	file, err := s.GetByID(ctx, userID, fileID)
	if err != nil {
		return nil, "", err
	}
	abs, err := s.storage.AbsPath(file.StoragePath)
	if err != nil {
		return nil, "", apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to resolve storage path")
	}
	return file, abs, nil
}

// OpenThumbnail return absolute path thumbnail.
func (s *FileService) OpenThumbnail(ctx context.Context, userID, fileID uuid.UUID) (string, error) {
	file, err := s.GetByID(ctx, userID, fileID)
	if err != nil {
		return "", err
	}
	if !file.HasThumbnail() {
		return "", apperrors.New(404, "THUMBNAIL_NOT_AVAILABLE", "Thumbnail not available for this file")
	}
	return s.storage.AbsPath(*file.ThumbnailPath)
}

// List file di folder dengan pagination.
type ListFilesInput struct {
	UserID   uuid.UUID
	FolderID *uuid.UUID
	Sort     string
	Order    string
	Page     int
	PerPage  int
}

func (s *FileService) List(ctx context.Context, in ListFilesInput) ([]models.File, int, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 || in.PerPage > 100 {
		in.PerPage = 20
	}
	offset := (in.Page - 1) * in.PerPage

	return s.files.ListByFolder(ctx, repositories.ListFilesParams{
		UserID:   in.UserID,
		FolderID: in.FolderID,
		Sort:     in.Sort,
		Order:    in.Order,
		Limit:    in.PerPage,
		Offset:   offset,
	})
}

// =============================================================================
// Mutate operations
// =============================================================================

// Rename rename file.
func (s *FileService) Rename(ctx context.Context, userID, fileID uuid.UUID, newName string) (*models.File, error) {
	newName = utils.SanitizeFilename(newName)
	if newName == "" {
		return nil, apperrors.ErrBadRequest("filename cannot be empty")
	}

	file, err := s.GetByID(ctx, userID, fileID)
	if err != nil {
		return nil, err
	}
	if file.Filename == newName {
		return file, nil
	}

	// Check conflict
	exists, err := s.files.ExistsByNameInFolder(ctx, userID, file.FolderID, newName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.New(409, "FILENAME_EXISTS", "A file with this name already exists in the folder")
	}

	if err := s.files.UpdateName(ctx, userID, fileID, newName); err != nil {
		return nil, err
	}
	file.Filename = newName
	return file, nil
}

// Move pindah file ke folder lain.
func (s *FileService) Move(ctx context.Context, userID, fileID uuid.UUID, newFolderID *uuid.UUID) (*models.File, error) {
	file, err := s.GetByID(ctx, userID, fileID)
	if err != nil {
		return nil, err
	}

	// Validate target folder
	if newFolderID != nil {
		folder, err := s.folders.GetByID(ctx, userID, *newFolderID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Target folder not found")
			}
			return nil, err
		}
		if folder.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot move to deleted folder")
		}
	}

	// Resolve filename conflict di target
	finalName, err := s.resolveFilenameConflict(ctx, userID, newFolderID, file.Filename)
	if err != nil {
		return nil, err
	}
	if finalName != file.Filename {
		if err := s.files.UpdateName(ctx, userID, fileID, finalName); err != nil {
			return nil, err
		}
		file.Filename = finalName
	}

	if err := s.files.UpdateFolder(ctx, userID, fileID, newFolderID); err != nil {
		return nil, err
	}
	file.FolderID = newFolderID
	return file, nil
}

// Copy duplikasi file. Storage di-copy fisik. Quota dicek lagi.
func (s *FileService) Copy(ctx context.Context, userID, fileID uuid.UUID, newFolderID *uuid.UUID, newName string) (*models.File, error) {
	src, err := s.GetByID(ctx, userID, fileID)
	if err != nil {
		return nil, err
	}

	// Validate target folder
	if newFolderID != nil {
		folder, err := s.folders.GetByID(ctx, userID, *newFolderID)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil, apperrors.New(404, "FOLDER_NOT_FOUND", "Target folder not found")
			}
			return nil, err
		}
		if folder.IsDeleted() {
			return nil, apperrors.ErrBadRequest("cannot copy to deleted folder")
		}
	}

	finalName := newName
	if finalName == "" {
		finalName = src.Filename
	}
	finalName = utils.SanitizeFilename(finalName)
	finalName, err = s.resolveFilenameConflict(ctx, userID, newFolderID, finalName)
	if err != nil {
		return nil, err
	}

	// Copy file fisik
	ext := ""
	if src.Extension != nil {
		ext = *src.Extension
	}
	newPath := storage.GenerateStoragePath(userID, ext)
	if _, err := s.storage.Copy(src.StoragePath, newPath); err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to copy file")
	}

	// Insert DB
	dup := &models.File{
		UserID:       userID,
		FolderID:     newFolderID,
		Filename:     finalName,
		OriginalName: src.OriginalName,
		Size:         src.Size,
		MimeType:     src.MimeType,
		Extension:    src.Extension,
		Checksum:     src.Checksum,
		StoragePath:  newPath,
	}

	if err := s.files.Create(ctx, dup); err != nil {
		_ = s.storage.Delete(newPath)
		if errors.Is(err, repositories.ErrQuotaExceeded) {
			return nil, apperrors.New(413, "QUOTA_EXCEEDED", "Storage quota exceeded")
		}
		return nil, err
	}

	// Generate thumbnail untuk copy (independent thumbnail file)
	if (utils.IsImageMime(dup.MimeType) || utils.IsVideoMime(dup.MimeType)) && s.thumbnail != nil {
		s.thumbnail.GenerateAsync(dup)
	}

	return dup, nil
}

// Delete soft-delete file (masuk trash).
func (s *FileService) Delete(ctx context.Context, userID, fileID uuid.UUID) error {
	if err := s.files.SoftDelete(ctx, userID, fileID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}

// =============================================================================
// Bulk
// =============================================================================

type BulkResult struct {
	Succeeded []uuid.UUID
	Failed    []BulkFailure
}

type BulkFailure struct {
	ID    uuid.UUID
	Error string
}

// BulkDelete soft-delete multiple files.
func (s *FileService) BulkDelete(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) BulkResult {
	res := BulkResult{}
	for _, id := range ids {
		if err := s.Delete(ctx, userID, id); err != nil {
			res.Failed = append(res.Failed, BulkFailure{ID: id, Error: err.Error()})
		} else {
			res.Succeeded = append(res.Succeeded, id)
		}
	}
	return res
}

// BulkMove pindah multiple files ke folder yang sama.
func (s *FileService) BulkMove(ctx context.Context, userID uuid.UUID, ids []uuid.UUID, targetFolderID *uuid.UUID) BulkResult {
	res := BulkResult{}
	for _, id := range ids {
		if _, err := s.Move(ctx, userID, id, targetFolderID); err != nil {
			res.Failed = append(res.Failed, BulkFailure{ID: id, Error: err.Error()})
		} else {
			res.Succeeded = append(res.Succeeded, id)
		}
	}
	return res
}

// =============================================================================
// Helpers
// =============================================================================

func (s *FileService) storageAbsPath(rel string) string {
	abs, _ := s.storage.AbsPath(rel)
	return abs
}

// resolveFilenameConflict cek conflict & return nama baru jika perlu.
func (s *FileService) resolveFilenameConflict(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, name string) (string, error) {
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

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	out := []byte{}
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
