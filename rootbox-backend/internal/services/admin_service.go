package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/alfanzaid/rootbox-backend/pkg/mailer"
	"github.com/alfanzaid/rootbox-backend/pkg/storage"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const adminPasswordResetExpiry = 1 * time.Hour

type AdminService struct {
	cfg            *config.Config
	users          *repositories.UserRepository
	files          *repositories.FileRepository
	resetTokens    *repositories.PasswordResetRepository
	refreshTokens  *repositories.RefreshTokenRepository
	activity       *repositories.ActivityRepository
	storage        *storage.Storage
	mailer         mailer.Mailer
}

func NewAdminService(
	cfg *config.Config,
	users *repositories.UserRepository,
	files *repositories.FileRepository,
	resetTokens *repositories.PasswordResetRepository,
	refreshTokens *repositories.RefreshTokenRepository,
	activity *repositories.ActivityRepository,
	storage *storage.Storage,
	mailer mailer.Mailer,
) *AdminService {
	return &AdminService{
		cfg: cfg, users: users, files: files,
		resetTokens: resetTokens, refreshTokens: refreshTokens, activity: activity,
		storage: storage, mailer: mailer,
	}
}

// =============================================================================
// User Management
// =============================================================================

type ListUsersInput struct {
	Status  string
	Search  string
	Page    int
	PerPage int
}

func (s *AdminService) ListUsers(ctx context.Context, in ListUsersInput) ([]models.User, int, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 || in.PerPage > 100 {
		in.PerPage = 20
	}
	return s.users.List(ctx, repositories.ListUsersParams{
		Status: in.Status,
		Search: in.Search,
		Limit:  in.PerPage,
		Offset: (in.Page - 1) * in.PerPage,
	})
}

func (s *AdminService) GetUser(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

type CreateUserInput struct {
	Username string
	Email    string
	Password string
	FullName string
	Role     string
	Quota    int64
}

// CreateUser admin create user (langsung active, tidak perlu verify email).
func (s *AdminService) CreateUser(ctx context.Context, in CreateUserInput) (*models.User, error) {
	if in.Role == "" {
		in.Role = models.RoleUser
	}
	if in.Role != models.RoleUser && in.Role != models.RoleAdmin {
		return nil, apperrors.ErrBadRequest("invalid role")
	}
	if in.Quota <= 0 {
		in.Quota = s.cfg.Storage.DefaultUserQuota
	}

	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
	}

	user := &models.User{
		Username:     strings.ToLower(strings.TrimSpace(in.Username)),
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash: hash,
		FullName:     strings.TrimSpace(in.FullName),
		Role:         in.Role,
		Status:       models.StatusActive,
		StorageQuota: in.Quota,
	}
	if err := s.users.Create(ctx, user); err != nil {
		var dup *repositories.ErrDuplicate
		if errors.As(err, &dup) {
			switch dup.Field {
			case "username":
				return nil, apperrors.ErrUsernameTaken
			case "email":
				return nil, apperrors.ErrEmailTaken
			}
		}
		return nil, err
	}
	return user, nil
}

func (s *AdminService) Suspend(ctx context.Context, userID uuid.UUID, reason string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrUserNotFound
		}
		return err
	}
	if user.IsAdmin() {
		return apperrors.ErrBadRequest("cannot suspend admin user")
	}

	if err := s.users.UpdateStatus(ctx, userID, models.StatusSuspended); err != nil {
		return err
	}
	// Revoke all refresh tokens (force logout)
	_ = s.refreshTokens.RevokeAllByUserID(ctx, userID)
	return nil
}

func (s *AdminService) Activate(ctx context.Context, userID uuid.UUID) error {
	if err := s.users.UpdateStatus(ctx, userID, models.StatusActive); err != nil {
		return err
	}
	return nil
}

func (s *AdminService) UpdateQuota(ctx context.Context, userID uuid.UUID, quota int64) error {
	if quota < 0 {
		return apperrors.ErrBadRequest("quota cannot be negative")
	}
	if err := s.users.UpdateQuota(ctx, userID, quota); err != nil {
		return err
	}
	return nil
}

func (s *AdminService) UpdateRole(ctx context.Context, userID uuid.UUID, role string) error {
	if role != models.RoleUser && role != models.RoleAdmin {
		return apperrors.ErrBadRequest("invalid role")
	}
	return s.users.UpdateRole(ctx, userID, role)
}

// DeleteUser hapus user beserta semua file fisik di storage.
func (s *AdminService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrUserNotFound
		}
		return err
	}
	if user.IsAdmin() {
		return apperrors.ErrBadRequest("cannot delete admin user")
	}

	// Delete user dari DB (cascade delete folders, files, shares, dll)
	if err := s.users.Delete(ctx, userID); err != nil {
		return err
	}

	// Hapus folder file fisik user
	userDir := storage.UserDir(userID)
	if absPath, err := s.storage.AbsPath(userDir); err == nil {
		// Hapus rekursif folder user
		_ = removeDirRecursive(absPath)
	}

	return nil
}

// AdminResetPassword trigger reset password flow (kirim email reset).
func (s *AdminService) AdminResetPassword(ctx context.Context, userID uuid.UUID) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrUserNotFound
		}
		return err
	}

	// Invalidate token aktif lain
	_ = s.resetTokens.InvalidateByUserID(ctx, userID)

	plainToken, err := utils.GenerateRandomToken(32)
	if err != nil {
		return err
	}
	tok := &models.PasswordResetToken{
		UserID:    userID,
		TokenHash: utils.HashToken(plainToken),
		ExpiresAt: time.Now().Add(adminPasswordResetExpiry),
	}
	if err := s.resetTokens.Create(ctx, tok); err != nil {
		return err
	}

	// Kirim email reset
	resetURL := s.cfg.App.FrontendURL + "/reset-password?token=" + plainToken
	email, err := mailer.BuildResetPasswordEmail(user.Email, mailer.TemplateData{
		AppName:     s.cfg.App.Name,
		UserName:    user.FullName,
		ActionURL:   resetURL,
		ExpiryHours: int(adminPasswordResetExpiry.Hours()),
	})
	if err != nil {
		return err
	}
	if err := s.mailer.Send(ctx, email); err != nil {
		utils.Logger().Error("failed to send admin reset password email",
			zap.String("user_id", userID.String()), zap.Error(err))
	}
	return nil
}
