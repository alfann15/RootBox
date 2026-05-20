package models

import (
	"time"

	"github.com/google/uuid"
)

// EmailVerificationToken record di tabel email_verification_tokens.
type EmailVerificationToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Email      string
	TokenHash  string
	ExpiresAt  time.Time
	VerifiedAt *time.Time
	CreatedAt  time.Time
}

// IsExpired cek apakah token sudah expired.
func (t *EmailVerificationToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// IsUsed cek apakah token sudah dipakai.
func (t *EmailVerificationToken) IsUsed() bool {
	return t.VerifiedAt != nil
}

// PasswordResetToken record di tabel password_reset_tokens.
type PasswordResetToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	IPAddress *string
	CreatedAt time.Time
}

func (t *PasswordResetToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

func (t *PasswordResetToken) IsUsed() bool {
	return t.UsedAt != nil
}

// RefreshToken record di tabel refresh_tokens.
type RefreshToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  string
	DeviceInfo *string
	IPAddress  *string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

func (t *RefreshToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

func (t *RefreshToken) IsRevoked() bool {
	return t.RevokedAt != nil
}

// IsValid cek apakah refresh token bisa dipakai (tidak expired, tidak revoked).
func (t *RefreshToken) IsValid() bool {
	return !t.IsExpired() && !t.IsRevoked()
}
