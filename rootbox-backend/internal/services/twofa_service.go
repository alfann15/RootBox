package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils/apperrors"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
	qrcode "github.com/skip2/go-qrcode"
)

const (
	twoFASecretSize  = 20 // 160 bit, recommended
	twoFABackupCount = 8
	twoFABackupBytes = 5 // 10 hex chars
)

type TwoFAService struct {
	cfg   *config.Config
	repo  *repositories.TwoFARepository
	users *repositories.UserRepository
}

func NewTwoFAService(
	cfg *config.Config,
	repo *repositories.TwoFARepository,
	users *repositories.UserRepository,
) *TwoFAService {
	return &TwoFAService{cfg: cfg, repo: repo, users: users}
}

// =============================================================================
// Status
// =============================================================================

// IsEnabled cek apakah user punya 2FA aktif.
func (s *TwoFAService) IsEnabled(ctx context.Context, userID uuid.UUID) (bool, error) {
	tfa, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	return tfa.Enabled, nil
}

// GetStatus return status setup 2FA user (untuk profile UI).
func (s *TwoFAService) GetStatus(ctx context.Context, userID uuid.UUID) (*models.User2FA, error) {
	tfa, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, nil // not setup
		}
		return nil, err
	}
	return tfa, nil
}

// =============================================================================
// Setup (generate secret, QR code)
// =============================================================================

// SetupResult hasil dari /2fa/setup - belum aktif sampai user verify code.
type SetupResult struct {
	Secret    string // raw secret (untuk manual entry)
	QRCodePNG []byte // PNG image base64-able
	URI       string // otpauth URI
}

// Setup generate secret baru. Belum mengaktifkan 2FA - user harus call Enable
// dengan kode dari authenticator app untuk mengaktifkan.
func (s *TwoFAService) Setup(ctx context.Context, userID uuid.UUID) (*SetupResult, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, apperrors.ErrUserNotFound
	}

	// Cek kalau sudah enabled, return error (user harus disable dulu)
	existing, err := s.repo.GetByUserID(ctx, userID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, err
	}
	if existing != nil && existing.Enabled {
		return nil, apperrors.New(409, "2FA_ALREADY_ENABLED", "2FA is already enabled. Disable it first to setup again.")
	}

	// Generate TOTP key
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      s.cfg.App.Name,
		AccountName: user.Email,
		SecretSize:  twoFASecretSize,
	})
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate TOTP")
	}

	// Save secret (belum enabled)
	tfa := &models.User2FA{
		UserID:  userID,
		Secret:  key.Secret(),
		Enabled: false,
	}
	if err := s.repo.Upsert(ctx, tfa); err != nil {
		return nil, err
	}

	// Generate QR code PNG
	qrPNG, err := qrcode.Encode(key.URL(), qrcode.Medium, 256)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate QR code")
	}

	return &SetupResult{
		Secret:    key.Secret(),
		QRCodePNG: qrPNG,
		URI:       key.URL(),
	}, nil
}

// =============================================================================
// Enable (verify code & activate)
// =============================================================================

// Enable verify TOTP code & aktifkan 2FA. Return backup codes.
func (s *TwoFAService) Enable(ctx context.Context, userID uuid.UUID, code string) ([]string, error) {
	tfa, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.New(400, "2FA_NOT_SETUP", "Run setup first to generate secret")
		}
		return nil, err
	}

	if tfa.Enabled {
		return nil, apperrors.New(409, "2FA_ALREADY_ENABLED", "2FA already enabled")
	}

	// Verify code
	if !totp.Validate(code, tfa.Secret) {
		return nil, apperrors.New(400, "INVALID_2FA_CODE", "Invalid 2FA code")
	}

	// Generate backup codes
	codes, err := generateBackupCodes(twoFABackupCount)
	if err != nil {
		return nil, apperrors.Wrap(err, 500, "INTERNAL_ERROR", "failed to generate backup codes")
	}

	now := time.Now()
	tfa.Enabled = true
	tfa.EnabledAt = &now
	tfa.BackupCodes = codes
	if err := s.repo.Upsert(ctx, tfa); err != nil {
		return nil, err
	}

	return codes, nil
}

// =============================================================================
// Disable
// =============================================================================

// Disable matikan 2FA setelah verify password atau code.
// Caller harus pastikan user sudah authenticated (verify password sebelum call).
func (s *TwoFAService) Disable(ctx context.Context, userID uuid.UUID) error {
	return s.repo.Delete(ctx, userID)
}

// =============================================================================
// Verify (login flow)
// =============================================================================

// VerifyCode verify TOTP code atau backup code. Return true kalau valid.
// Backup code yang dipakai akan dihapus dari list.
func (s *TwoFAService) VerifyCode(ctx context.Context, userID uuid.UUID, code string) (bool, error) {
	tfa, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if !tfa.Enabled {
		return false, nil
	}

	// Coba TOTP code dulu
	if totp.Validate(code, tfa.Secret) {
		_ = s.repo.MarkUsed(ctx, userID)
		return true, nil
	}

	// Cek backup codes
	for i, bc := range tfa.BackupCodes {
		if bc == code {
			// Hapus code yang dipakai
			remaining := append(tfa.BackupCodes[:i:i], tfa.BackupCodes[i+1:]...)
			_ = s.repo.UpdateBackupCodes(ctx, userID, remaining)
			return true, nil
		}
	}

	return false, nil
}

// =============================================================================
// Helpers
// =============================================================================

// generateBackupCodes random 8 codes dengan format "XXXX-XXXX" (10 hex chars).
func generateBackupCodes(count int) ([]string, error) {
	codes := make([]string, 0, count)
	for i := 0; i < count; i++ {
		b := make([]byte, twoFABackupBytes)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		hex := hex.EncodeToString(b) // 10 chars
		// Format: "abcd-efghij"
		codes = append(codes, fmt.Sprintf("%s-%s", hex[:4], hex[4:]))
	}
	return codes, nil
}

// EncodeBase32 helper untuk display secret manual entry (tested).
var _ = base32.StdEncoding
var _ = bytes.NewBuffer
