package services

import (
	"context"
	"errors"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TrashService struct {
	cfg     *config.Config
	files   *repositories.FileRepository
	storage *storage.Storage
}

func NewTrashService(cfg *config.Config, files *repositories.FileRepository, storage *storage.Storage) *TrashService {
	return &TrashService{cfg: cfg, files: files, storage: storage}
}

// TrashItem item di trash.
type TrashItem struct {
	File         *models.File
	AutoDeleteAt time.Time
}

// List file di trash dengan pagination.
func (s *TrashService) List(ctx context.Context, userID uuid.UUID, page, perPage int) ([]TrashItem, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	files, total, err := s.files.ListTrashed(ctx, userID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, err
	}

	retention := time.Duration(s.cfg.TrashRetentionDays) * 24 * time.Hour
	items := make([]TrashItem, 0, len(files))
	for i := range files {
		item := TrashItem{File: &files[i]}
		if files[i].DeletedAt != nil {
			item.AutoDeleteAt = files[i].DeletedAt.Add(retention)
		}
		items = append(items, item)
	}
	return items, total, nil
}

// Restore kembalikan file dari trash.
func (s *TrashService) Restore(ctx context.Context, userID, fileID uuid.UUID) (*models.File, error) {
	if err := s.files.Restore(ctx, userID, fileID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return s.files.GetByID(ctx, userID, fileID, false)
}

// PermanentDelete hapus permanent: file dari DB + filesystem + decrement storage.
func (s *TrashService) PermanentDelete(ctx context.Context, userID, fileID uuid.UUID) error {
	storagePath, thumbnailPath, _, err := s.files.PermanentDelete(ctx, userID, fileID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}

	// Hapus file fisik (errors di-log saja, DB sudah committed)
	if err := s.storage.Delete(storagePath); err != nil {
		utils.Logger().Warn("failed to delete file from storage",
			zap.String("path", storagePath), zap.Error(err))
	}
	if thumbnailPath != nil {
		if err := s.storage.Delete(*thumbnailPath); err != nil {
			utils.Logger().Warn("failed to delete thumbnail",
				zap.String("path", *thumbnailPath), zap.Error(err))
		}
	}
	return nil
}

// EmptyTrash hapus permanent semua file di trash user.
type EmptyTrashResult struct {
	DeletedCount int
	FreedSpace   int64
	Errors       int
}

func (s *TrashService) EmptyTrash(ctx context.Context, userID uuid.UUID) (*EmptyTrashResult, error) {
	res := &EmptyTrashResult{}

	for {
		files, _, err := s.files.ListTrashed(ctx, userID, 100, 0)
		if err != nil {
			return res, err
		}
		if len(files) == 0 {
			break
		}

		for i := range files {
			if err := s.PermanentDelete(ctx, userID, files[i].ID); err != nil {
				res.Errors++
				utils.Logger().Warn("failed to permanent delete in empty trash",
					zap.String("file_id", files[i].ID.String()), zap.Error(err))
				continue
			}
			res.DeletedCount++
			res.FreedSpace += files[i].Size
		}
	}
	return res, nil
}

// CleanupExpired auto-delete file yang sudah > retention days di trash.
// Dipanggil dari cron job. Return jumlah yang dihapus.
func (s *TrashService) CleanupExpired(ctx context.Context) (int, error) {
	retention := s.cfg.TrashRetentionDays
	deleted := 0

	for {
		files, err := s.files.ListExpiredTrash(ctx, retention, 100)
		if err != nil {
			return deleted, err
		}
		if len(files) == 0 {
			break
		}

		for i := range files {
			if err := s.PermanentDelete(ctx, files[i].UserID, files[i].ID); err != nil {
				utils.Logger().Warn("failed to cleanup trashed file",
					zap.String("file_id", files[i].ID.String()), zap.Error(err))
				continue
			}
			deleted++
		}

		if len(files) < 100 {
			break
		}
	}
	return deleted, nil
}
