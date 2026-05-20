package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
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
	"golang.org/x/image/draw"

	_ "image/gif"
	_ "image/png"
)

// UserService menampung logic untuk user profile management.
type UserService struct {
	cfg           *config.Config
	users         *repositories.UserRepository
	emailTokens   *repositories.EmailVerificationRepository
	refreshTokens *repositories.RefreshTokenRepository
	activity      *repositories.ActivityRepository
	mailer        mailer.Mailer
	storage       *storage.Storage
}

func NewUserService(
	cfg *config.Config,
	users *repositories.UserRepository,
	emailTokens *repositories.EmailVerificationRepository,
	refreshTokens *repositories.RefreshTokenRepository,
	activity *repositories.ActivityRepository,
	mailer mailer.Mailer,
	storageBackend *storage.Storage,
) *UserService {
	return &UserService{
		cfg:           cfg,
		users:         users,
		emailTokens:   emailTokens,
		refreshTokens: refreshTokens,
		activity:      activity,
		mailer:        mailer,
		storage:       storageBackend,
	}
}

// GetByID return user (untuk endpoint /users/me).
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

// UpdateProfileInput input untuk update profile.
type UpdateProfileInput struct {
	FullName *string
	Email    *string
}

// UpdateProfile update full name dan/atau email.
// Jika email berubah, status di-set unverified dan email verifikasi dikirim.
func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, in UpdateProfileInput, ipAddress, userAgent string) (*models.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrUserNotFound
		}
		return nil, err
	}

	// Update full_name jika ada
	if in.FullName != nil {
		fn := strings.TrimSpace(*in.FullName)
		if fn != "" {
			if err := s.users.UpdateProfile(ctx, userID, &fn, nil); err != nil {
				return nil, err
			}
			user.FullName = fn
		}
	}

	// Update email jika ada & berbeda
	if in.Email != nil {
		newEmail := strings.ToLower(strings.TrimSpace(*in.Email))
		if newEmail != "" && newEmail != user.Email {
			// Cek email tidak dipakai user lain
			existing, err := s.users.GetByEmail(ctx, newEmail)
			if err != nil && !errors.Is(err, repositories.ErrNotFound) {
				return nil, err
			}
			if existing != nil && existing.ID != userID {
				return nil, apperrors.ErrEmailTaken
			}

			if err := s.users.UpdateEmail(ctx, userID, newEmail, models.StatusUnverified); err != nil {
				var dup *repositories.ErrDuplicate
				if errors.As(err, &dup) {
					return nil, apperrors.ErrEmailTaken
				}
				return nil, err
			}
			user.Email = newEmail
			user.Status = models.StatusUnverified

			// Kirim email verifikasi
			if err := s.sendEmailVerification(ctx, user); err != nil {
				utils.Logger().Error("failed to send email verification on email change",
					zap.String("user_id", userID.String()), zap.Error(err))
			}

			s.logActivity(ctx, &userID, models.ActionUserEmailChanged, ipAddress, userAgent, nil)
		}
	}

	s.logActivity(ctx, &userID, models.ActionUserProfileUpdated, ipAddress, userAgent, nil)

	// Reload user untuk dapat data terbaru
	return s.users.GetByID(ctx, userID)
}

// sendEmailVerification helper untuk update email flow.
func (s *UserService) sendEmailVerification(ctx context.Context, user *models.User) error {
	plainToken, err := utils.GenerateRandomToken(tokenByteLength)
	if err != nil {
		return err
	}

	_ = s.emailTokens.DeleteByUserID(ctx, user.ID)

	tok := &models.EmailVerificationToken{
		UserID:    user.ID,
		Email:     user.Email,
		TokenHash: utils.HashToken(plainToken),
		ExpiresAt: time.Now().Add(emailVerifyTokenExpiry),
	}
	if err := s.emailTokens.Create(ctx, tok); err != nil {
		return err
	}

	verifyURL := s.cfg.App.FrontendURL + "/verify-email?token=" + plainToken
	email, err := mailer.BuildVerifyEmail(user.Email, mailer.TemplateData{
		AppName:     s.cfg.App.Name,
		UserName:    user.FullName,
		ActionURL:   verifyURL,
		ExpiryHours: int(emailVerifyTokenExpiry.Hours()),
	})
	if err != nil {
		return err
	}
	return s.mailer.Send(ctx, email)
}

// ChangePassword input.
type ChangePasswordInput struct {
	CurrentPassword string
	NewPassword     string
	IPAddress       string
	UserAgent       string
}

// ChangePassword ganti password user (perlu password lama).
func (s *UserService) ChangePassword(ctx context.Context, userID uuid.UUID, in ChangePasswordInput) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return apperrors.ErrUserNotFound
	}

	if !utils.VerifyPassword(user.PasswordHash, in.CurrentPassword) {
		return apperrors.ErrCurrentPasswordWrong
	}

	if err := utils.ValidatePasswordStrength(in.NewPassword); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", err.Error())
	}

	if in.CurrentPassword == in.NewPassword {
		return apperrors.New(400, "SAME_PASSWORD", "New password must be different from current password")
	}

	newHash, err := utils.HashPassword(in.NewPassword)
	if err != nil {
		return apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
	}

	if err := s.users.UpdatePassword(ctx, userID, newHash); err != nil {
		return err
	}

	// Revoke semua refresh token kecuali current session
	_ = s.refreshTokens.RevokeAllByUserID(ctx, userID)

	// Send notification email
	notif, err := mailer.BuildPasswordChangedEmail(user.Email, mailer.TemplateData{
		AppName:   s.cfg.App.Name,
		UserName:  user.FullName,
		IPAddress: in.IPAddress,
		UserAgent: in.UserAgent,
	})
	if err == nil {
		_ = s.mailer.Send(ctx, notif)
	}

	s.logActivity(ctx, &userID, models.ActionUserPasswordChanged, in.IPAddress, in.UserAgent, nil)
	return nil
}

// GetActivityLog list activity user.
func (s *UserService) GetActivityLog(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.ActivityLog, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := (page - 1) * perPage
	return s.activity.ListByUserID(ctx, userID.String(), "", perPage, offset)
}

func (s *UserService) logActivity(ctx context.Context, userID *uuid.UUID, action, ip, ua string, metadata map[string]any) {
	log := &models.ActivityLog{
		UserID: userID,
		Action: action,
	}
	if ip != "" {
		log.IPAddress = &ip
	}
	if ua != "" {
		log.UserAgent = &ua
	}
	if metadata != nil {
		log.Metadata = metadata
	}
	if err := s.activity.Create(ctx, log); err != nil {
		utils.Logger().Warn("failed to log activity",
			zap.String("action", action), zap.Error(err))
	}
}



// =============================================================================
// Avatar
// =============================================================================

const avatarMaxSize = 5 * 1024 * 1024 // 5 MB
const avatarSize = 256                // 256x256 square

// UploadAvatar process & save avatar file untuk user.
// srcAbsPath = path absolut ke file temp yang sudah di-upload.
func (s *UserService) UploadAvatar(ctx context.Context, userID uuid.UUID, srcAbsPath string, mimeType string) (string, error) {
	if !utils.IsImageMime(mimeType) {
		return "", apperrors.New(400, "INVALID_FILE_TYPE", "Avatar must be an image")
	}

	srcFile, err := os.Open(srcAbsPath)
	if err != nil {
		return "", apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to open avatar")
	}
	defer srcFile.Close()

	img, _, err := image.Decode(srcFile)
	if err != nil {
		return "", apperrors.New(400, "INVALID_FILE_TYPE", "Could not decode image")
	}

	thumb := resizeToSquare(img, avatarSize)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, thumb, &jpeg.Options{Quality: 90}); err != nil {
		return "", apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to encode avatar")
	}

	// Hapus avatar lama
	user, err := s.users.GetByID(ctx, userID)
	if err == nil && user.AvatarURL != nil {
		_ = s.storage.Delete(*user.AvatarURL)
	}

	// Save ke storage/users/{userId}/avatar/{uuid}.jpg
	avatarID := uuid.New()
	avatarRelPath := filepath.ToSlash(filepath.Join(
		"users", userID.String(), "avatar", avatarID.String()+".jpg",
	))
	if _, err := s.storage.Save(avatarRelPath, &buf); err != nil {
		return "", apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save avatar")
	}

	if err := s.users.UpdateAvatar(ctx, userID, &avatarRelPath); err != nil {
		_ = s.storage.Delete(avatarRelPath)
		return "", err
	}

	s.logActivity(ctx, &userID, models.ActionUserAvatarUpdated, "", "", nil)
	return avatarRelPath, nil
}

// DeleteAvatar hapus avatar user.
func (s *UserService) DeleteAvatar(ctx context.Context, userID uuid.UUID) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return apperrors.ErrUserNotFound
	}
	if user.AvatarURL == nil {
		return nil
	}
	_ = s.storage.Delete(*user.AvatarURL)
	return s.users.UpdateAvatar(ctx, userID, nil)
}

// GetAvatarPath return absolute path avatar.
func (s *UserService) GetAvatarPath(ctx context.Context, userID uuid.UUID) (string, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return "", apperrors.ErrUserNotFound
	}
	if user.AvatarURL == nil {
		return "", apperrors.ErrNotFound
	}
	abs, err := s.storage.AbsPath(*user.AvatarURL)
	if err != nil {
		return "", err
	}
	return abs, nil
}

// AvatarMaxSize return ukuran max avatar dalam bytes.
func (s *UserService) AvatarMaxSize() int64 {
	return avatarMaxSize
}

// resizeToSquare crop center jadi square, lalu scale ke targetSize.
func resizeToSquare(src image.Image, targetSize int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	side := w
	if h < side {
		side = h
	}
	x := bounds.Min.X + (w-side)/2
	y := bounds.Min.Y + (h-side)/2
	cropRect := image.Rect(x, y, x+side, y+side)

	dst := image.NewRGBA(image.Rect(0, 0, targetSize, targetSize))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, cropRect, draw.Over, nil)
	return dst
}
