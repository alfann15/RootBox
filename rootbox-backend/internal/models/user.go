package models

import (
	"time"

	"github.com/google/uuid"
)

// Role constants
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User status constants
const (
	StatusUnverified = "unverified"
	StatusActive     = "active"
	StatusSuspended  = "suspended"
)

// User merepresentasikan record di tabel users.
type User struct {
	ID                uuid.UUID  `json:"id"`
	Username          string     `json:"username"`
	Email             string     `json:"email"`
	PasswordHash      string     `json:"-"`
	FullName          string     `json:"full_name"`
	AvatarURL         *string    `json:"avatar_url,omitempty"`
	Role              string     `json:"role"`
	Status            string     `json:"status"`
	StorageUsed       int64      `json:"storage_used"`
	StorageQuota      int64      `json:"storage_quota"`
	FailedLoginCount  int        `json:"-"`
	LockedUntil       *time.Time `json:"-"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	LastLoginIP       *string    `json:"-"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// IsActive return true jika user bisa login & beraktivitas.
func (u *User) IsActive() bool {
	return u.Status == StatusActive
}

// IsAdmin return true jika user adalah admin.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsLocked return true jika account sedang di-lock karena failed login.
func (u *User) IsLocked() bool {
	return u.LockedUntil != nil && u.LockedUntil.After(time.Now())
}

// StoragePercentage return persentase storage yang sudah digunakan.
func (u *User) StoragePercentage() int {
	if u.StorageQuota == 0 {
		return 0
	}
	return int((u.StorageUsed * 100) / u.StorageQuota)
}
