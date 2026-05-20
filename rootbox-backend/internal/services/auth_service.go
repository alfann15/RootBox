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
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	failedLoginThreshold = 5
	lockoutDuration      = 15 * time.Minute

	emailVerifyTokenExpiry = 24 * time.Hour
	passwordResetExpiry    = 1 * time.Hour

	tokenByteLength = 32 // 64 hex chars
)

// AuthService menampung semua logic autentikasi.
type AuthService struct {
	cfg            *config.Config
	users          *repositories.UserRepository
	emailTokens    *repositories.EmailVerificationRepository
	resetTokens    *repositories.PasswordResetRepository
	refreshTokens  *repositories.RefreshTokenRepository
	activity       *repositories.ActivityRepository
	mailer         mailer.Mailer
	jwt            *utils.JWTManager
	twofa          *TwoFAService
}

// NewAuthService membuat AuthService.
func NewAuthService(
	cfg *config.Config,
	users *repositories.UserRepository,
	emailTokens *repositories.EmailVerificationRepository,
	resetTokens *repositories.PasswordResetRepository,
	refreshTokens *repositories.RefreshTokenRepository,
	activity *repositories.ActivityRepository,
	mailer mailer.Mailer,
	jwtMgr *utils.JWTManager,
	twofa *TwoFAService,
) *AuthService {
	return &AuthService{
		cfg:           cfg,
		users:         users,
		emailTokens:   emailTokens,
		resetTokens:   resetTokens,
		refreshTokens: refreshTokens,
		activity:      activity,
		mailer:        mailer,
		jwt:           jwtMgr,
		twofa:         twofa,
	}
}

// SetTwoFA inject TwoFAService (untuk hindari circular dependency saat init).
func (s *AuthService) SetTwoFA(twofa *TwoFAService) {
	s.twofa = twofa
}

// =============================================================================
// Register
// =============================================================================

type RegisterInput struct {
	Username  string
	Email     string
	Password  string
	FullName  string
	IPAddress string
	UserAgent string
}

// Register membuat user baru, kirim email verifikasi.
// Return user yang baru dibuat (status: unverified).
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*models.User, error) {
	// Normalize input
	in.Username = strings.ToLower(strings.TrimSpace(in.Username))
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))

	// Hash password
	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
	}

	// Insert user
	user := &models.User{
		Username:     in.Username,
		Email:        in.Email,
		PasswordHash: hash,
		FullName:     strings.TrimSpace(in.FullName),
		Role:         models.RoleUser,
		Status:       models.StatusUnverified,
		StorageQuota: s.cfg.Storage.DefaultUserQuota,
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
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to create user")
	}

	// Generate & save verification token
	if err := s.sendVerificationEmail(ctx, user); err != nil {
		// User sudah dibuat, kalau email gagal cuma log (user bisa request resend)
		utils.Logger().Error("failed to send verification email",
			zap.String("user_id", user.ID.String()), zap.Error(err))
	}

	// Activity log
	s.logActivity(ctx, &user.ID, models.ActionUserRegister, in.IPAddress, in.UserAgent, nil)

	return user, nil
}

// sendVerificationEmail buat token & kirim email.
func (s *AuthService) sendVerificationEmail(ctx context.Context, user *models.User) error {
	plainToken, err := utils.GenerateRandomToken(tokenByteLength)
	if err != nil {
		return err
	}

	tokenHash := utils.HashToken(plainToken)
	tok := &models.EmailVerificationToken{
		UserID:    user.ID,
		Email:     user.Email,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(emailVerifyTokenExpiry),
	}
	if err := s.emailTokens.Create(ctx, tok); err != nil {
		return err
	}

	// Build email - link ke FRONTEND, bukan backend (frontend page yang call API)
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

// =============================================================================
// Email Verification
// =============================================================================

// VerifyEmail validasi token dan set status user jadi active.
func (s *AuthService) VerifyEmail(ctx context.Context, plainToken string) error {
	if plainToken == "" {
		return apperrors.ErrInvalidToken
	}
	hash := utils.HashToken(plainToken)

	tok, err := s.emailTokens.GetByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrInvalidToken
		}
		return err
	}

	if tok.IsUsed() {
		return apperrors.ErrTokenUsed
	}
	if tok.IsExpired() {
		return apperrors.ErrTokenExpired
	}

	// Mark verified
	if err := s.emailTokens.MarkVerified(ctx, tok.ID); err != nil {
		return err
	}

	// Update user status & email (in case email changed)
	if err := s.users.UpdateEmail(ctx, tok.UserID, tok.Email, models.StatusActive); err != nil {
		return err
	}

	s.logActivity(ctx, &tok.UserID, models.ActionUserEmailVerified, "", "", nil)
	return nil
}

// ResendVerification kirim ulang email verifikasi.
func (s *AuthService) ResendVerification(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		// Jangan bocorin email tidak ada (security)
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		return err
	}

	if user.Status != models.StatusUnverified {
		// Already verified atau suspended
		return nil
	}

	// Hapus token lama yang belum dipakai
	_ = s.emailTokens.DeleteByUserID(ctx, user.ID)

	if err := s.sendVerificationEmail(ctx, user); err != nil {
		return err
	}

	s.logActivity(ctx, &user.ID, models.ActionUserEmailResent, "", "", nil)
	return nil
}

// =============================================================================
// Login
// =============================================================================

type LoginInput struct {
	Identifier string // email atau username
	Password   string
	TOTPCode   string // optional, kalau 2FA enabled
	IPAddress  string
	UserAgent  string
}

type LoginResult struct {
	User              *models.User
	AccessToken       string
	RefreshToken      string
	ExpiresIn         int  // seconds
	TwoFactorRequired bool // true kalau user 2FA enabled & TOTPCode kosong
}

// Login authenticate user via email/username + password (+ optional TOTP).
func (s *AuthService) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	identifier := strings.TrimSpace(in.Identifier)

	user, err := s.users.GetByIdentifier(ctx, identifier)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			s.logActivity(ctx, nil, models.ActionUserLoginFailed, in.IPAddress, in.UserAgent,
				map[string]any{"reason": "user_not_found", "identifier": identifier})
			return nil, apperrors.ErrInvalidCredentials
		}
		return nil, err
	}

	// Check status
	if user.Status == models.StatusSuspended {
		return nil, apperrors.ErrAccountSuspended
	}
	if user.Status == models.StatusUnverified {
		return nil, apperrors.ErrAccountUnverified
	}

	// Check lock
	if user.IsLocked() {
		return nil, apperrors.ErrAccountLocked
	}

	// Verify password
	if !utils.VerifyPassword(user.PasswordHash, in.Password) {
		_ = s.users.IncrementFailedLogin(ctx, user.ID, failedLoginThreshold, lockoutDuration)
		s.logActivity(ctx, &user.ID, models.ActionUserLoginFailed, in.IPAddress, in.UserAgent,
			map[string]any{"reason": "wrong_password"})
		return nil, apperrors.ErrInvalidCredentials
	}

	// 2FA check
	if s.twofa != nil {
		enabled, err := s.twofa.IsEnabled(ctx, user.ID)
		if err == nil && enabled {
			if in.TOTPCode == "" {
				// Password benar tapi butuh 2FA code
				return &LoginResult{
					User:              user,
					TwoFactorRequired: true,
				}, nil
			}
			ok, err := s.twofa.VerifyCode(ctx, user.ID, in.TOTPCode)
			if err != nil {
				return nil, err
			}
			if !ok {
				s.logActivity(ctx, &user.ID, models.ActionUserLoginFailed, in.IPAddress, in.UserAgent,
					map[string]any{"reason": "invalid_2fa"})
				return nil, apperrors.New(401, "INVALID_2FA_CODE", "Invalid 2FA code")
			}
		}
	}

	// Update last login + reset counter
	_ = s.users.UpdateLastLogin(ctx, user.ID, in.IPAddress)

	// Generate tokens
	result, err := s.issueTokens(ctx, user, in.IPAddress, in.UserAgent)
	if err != nil {
		return nil, err
	}

	s.logActivity(ctx, &user.ID, models.ActionUserLogin, in.IPAddress, in.UserAgent, nil)
	return result, nil
}

// issueTokens generate access + refresh token, simpan refresh ke DB.
func (s *AuthService) issueTokens(ctx context.Context, user *models.User, ip, userAgent string) (*LoginResult, error) {
	accessToken, _, err := s.jwt.GenerateAccessToken(user.ID, user.Username, user.Role)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate access token")
	}

	plainRefresh, err := utils.GenerateRandomToken(tokenByteLength)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate refresh token")
	}
	refreshHash := utils.HashToken(plainRefresh)

	rtok := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: refreshHash,
		ExpiresAt: time.Now().Add(s.jwt.RefreshExpiry()),
	}
	if ip != "" {
		rtok.IPAddress = &ip
	}
	if userAgent != "" {
		rtok.DeviceInfo = &userAgent
	}

	if err := s.refreshTokens.Create(ctx, rtok); err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to save refresh token")
	}

	return &LoginResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: plainRefresh,
		ExpiresIn:    int(s.jwt.AccessExpiry().Seconds()),
	}, nil
}

// =============================================================================
// Logout & Refresh
// =============================================================================

// Logout revoke refresh token.
func (s *AuthService) Logout(ctx context.Context, plainRefreshToken string, userID *uuid.UUID, ip, userAgent string) error {
	if plainRefreshToken == "" {
		return nil
	}
	hash := utils.HashToken(plainRefreshToken)
	tok, err := s.refreshTokens.GetByTokenHash(ctx, hash)
	if err != nil {
		return nil // tidak revealing
	}
	_ = s.refreshTokens.Revoke(ctx, tok.ID)

	if userID != nil {
		s.logActivity(ctx, userID, models.ActionUserLogout, ip, userAgent, nil)
	}
	return nil
}

// RefreshToken rotate refresh token: revoke yang lama, buat yang baru.
func (s *AuthService) RefreshToken(ctx context.Context, plainRefresh, ip, userAgent string) (*LoginResult, error) {
	if plainRefresh == "" {
		return nil, apperrors.ErrInvalidToken
	}
	hash := utils.HashToken(plainRefresh)

	tok, err := s.refreshTokens.GetByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrInvalidToken
		}
		return nil, err
	}

	if !tok.IsValid() {
		return nil, apperrors.ErrTokenExpired
	}

	user, err := s.users.GetByID(ctx, tok.UserID)
	if err != nil {
		return nil, apperrors.ErrInvalidToken
	}

	if user.Status != models.StatusActive {
		return nil, apperrors.ErrAccountSuspended
	}

	// Revoke old, issue new
	_ = s.refreshTokens.Revoke(ctx, tok.ID)
	return s.issueTokens(ctx, user, ip, userAgent)
}

// =============================================================================
// Forgot / Reset Password
// =============================================================================

// ForgotPassword generate reset token, kirim email.
// Selalu return nil error untuk security (jangan bocorin user existence).
func (s *AuthService) ForgotPassword(ctx context.Context, identifier, ipAddress, userAgent string) error {
	user, err := s.users.GetByIdentifier(ctx, strings.TrimSpace(identifier))
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		return err
	}

	if user.Status == models.StatusSuspended {
		return nil
	}

	// Invalidate token aktif sebelumnya
	_ = s.resetTokens.InvalidateByUserID(ctx, user.ID)

	plainToken, err := utils.GenerateRandomToken(tokenByteLength)
	if err != nil {
		return err
	}

	tok := &models.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: utils.HashToken(plainToken),
		ExpiresAt: time.Now().Add(passwordResetExpiry),
	}
	if ipAddress != "" {
		tok.IPAddress = &ipAddress
	}
	if err := s.resetTokens.Create(ctx, tok); err != nil {
		return err
	}

	resetURL := s.cfg.App.FrontendURL + "/reset-password?token=" + plainToken
	email, err := mailer.BuildResetPasswordEmail(user.Email, mailer.TemplateData{
		AppName:     s.cfg.App.Name,
		UserName:    user.FullName,
		ActionURL:   resetURL,
		ExpiryHours: int(passwordResetExpiry.Hours()),
	})
	if err != nil {
		return err
	}

	if err := s.mailer.Send(ctx, email); err != nil {
		utils.Logger().Error("failed to send reset email",
			zap.String("user_id", user.ID.String()), zap.Error(err))
		return nil // tetap silent
	}

	s.logActivity(ctx, &user.ID, models.ActionUserPasswordResetRequested, ipAddress, userAgent, nil)
	return nil
}

// ResetPassword validate token, update password user.
func (s *AuthService) ResetPassword(ctx context.Context, plainToken, newPassword, ipAddress, userAgent string) error {
	if err := utils.ValidatePasswordStrength(newPassword); err != nil {
		return apperrors.New(400, "VALIDATION_ERROR", err.Error())
	}

	hash := utils.HashToken(plainToken)
	tok, err := s.resetTokens.GetByTokenHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return apperrors.ErrInvalidToken
		}
		return err
	}

	if tok.IsUsed() {
		return apperrors.ErrTokenUsed
	}
	if tok.IsExpired() {
		return apperrors.ErrTokenExpired
	}

	user, err := s.users.GetByID(ctx, tok.UserID)
	if err != nil {
		return apperrors.ErrInvalidToken
	}

	pwdHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to hash password")
	}

	if err := s.users.UpdatePassword(ctx, user.ID, pwdHash); err != nil {
		return err
	}

	// Mark token used
	_ = s.resetTokens.MarkUsed(ctx, tok.ID)
	// Revoke semua refresh token (force re-login di semua device)
	_ = s.refreshTokens.RevokeAllByUserID(ctx, user.ID)

	// Kirim email konfirmasi
	notif, err := mailer.BuildPasswordChangedEmail(user.Email, mailer.TemplateData{
		AppName:   s.cfg.App.Name,
		UserName:  user.FullName,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	})
	if err == nil {
		_ = s.mailer.Send(ctx, notif)
	}

	s.logActivity(ctx, &user.ID, models.ActionUserPasswordResetCompleted, ipAddress, userAgent, nil)
	return nil
}

// =============================================================================
// Helpers
// =============================================================================

func (s *AuthService) logActivity(ctx context.Context, userID *uuid.UUID, action, ip, ua string, metadata map[string]any) {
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
