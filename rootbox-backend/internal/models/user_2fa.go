package models

import (
	"time"

	"github.com/google/uuid"
)

// User2FA struktur untuk 2FA setup user.
type User2FA struct {
	UserID      uuid.UUID  `json:"user_id"`
	Secret      string     `json:"-"` // jangan expose secret ke API
	Enabled     bool       `json:"enabled"`
	BackupCodes []string   `json:"-"` // jangan expose backup codes
	EnabledAt   *time.Time `json:"enabled_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// HasBackupCodes return true kalau ada backup codes available.
func (u *User2FA) HasBackupCodes() bool {
	return len(u.BackupCodes) > 0
}
