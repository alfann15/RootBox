package services

import (
	"context"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// Scheduler menampung semua background job.
type Scheduler struct {
	cron *cron.Cron

	trash         *TrashService
	emailTokens   *repositories.EmailVerificationRepository
	resetTokens   *repositories.PasswordResetRepository
	refreshTokens *repositories.RefreshTokenRepository
	uploads       *repositories.UploadSessionRepository
	storage       *storage.Storage
}

// NewScheduler buat scheduler baru.
func NewScheduler(
	trash *TrashService,
	emailTokens *repositories.EmailVerificationRepository,
	resetTokens *repositories.PasswordResetRepository,
	refreshTokens *repositories.RefreshTokenRepository,
	uploads *repositories.UploadSessionRepository,
	storage *storage.Storage,
) *Scheduler {
	return &Scheduler{
		cron:          cron.New(),
		trash:         trash,
		emailTokens:   emailTokens,
		resetTokens:   resetTokens,
		refreshTokens: refreshTokens,
		uploads:       uploads,
		storage:       storage,
	}
}

// Start register & jalankan semua jobs.
func (s *Scheduler) Start() error {
	// Cleanup trash setiap hari jam 02:00
	if _, err := s.cron.AddFunc("0 2 * * *", s.cleanupTrash); err != nil {
		return err
	}
	// Cleanup expired tokens setiap jam
	if _, err := s.cron.AddFunc("@hourly", s.cleanupExpiredTokens); err != nil {
		return err
	}
	// Cleanup expired upload sessions setiap 30 menit
	if _, err := s.cron.AddFunc("*/30 * * * *", s.cleanupExpiredUploads); err != nil {
		return err
	}

	s.cron.Start()
	utils.Logger().Info("scheduler started",
		zap.Int("jobs", len(s.cron.Entries())))
	return nil
}

// Stop stop scheduler dengan graceful (tunggu running job selesai).
func (s *Scheduler) Stop() {
	if s.cron != nil {
		ctx := s.cron.Stop()
		<-ctx.Done()
	}
	utils.Logger().Info("scheduler stopped")
}

// =============================================================================
// Job implementations
// =============================================================================

func (s *Scheduler) cleanupTrash() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	utils.Logger().Info("cron: cleanup trash started")
	count, err := s.trash.CleanupExpired(ctx)
	if err != nil {
		utils.Logger().Error("cleanup trash failed", zap.Error(err))
		return
	}
	utils.Logger().Info("cron: cleanup trash done", zap.Int("deleted", count))
}

func (s *Scheduler) cleanupExpiredTokens() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	emailDel, _ := s.emailTokens.DeleteExpired(ctx)
	refreshDel, _ := s.refreshTokens.DeleteExpired(ctx)

	utils.Logger().Info("cron: cleanup tokens",
		zap.Int64("email_tokens", emailDel),
		zap.Int64("refresh_tokens", refreshDel),
	)
}

func (s *Scheduler) cleanupExpiredUploads() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sessions, err := s.uploads.ListExpired(ctx)
	if err != nil {
		utils.Logger().Error("list expired uploads failed", zap.Error(err))
		return
	}

	deleted := 0
	for i := range sessions {
		// Hapus temp file
		_ = s.storage.Delete(sessions[i].StorageTempPath)
		// Hapus session
		if err := s.uploads.Delete(ctx, sessions[i].ID); err == nil {
			deleted++
		}
	}
	if deleted > 0 {
		utils.Logger().Info("cron: cleanup expired uploads", zap.Int("count", deleted))
	}
}
