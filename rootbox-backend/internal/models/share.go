package models

import (
	"time"

	"github.com/google/uuid"
)

// Permission constants
const (
	PermissionView     = "view"
	PermissionDownload = "download"
	PermissionEdit     = "edit"
)

// Share represents a shared file or folder link.
type Share struct {
	ID            uuid.UUID  `json:"id"`
	FileID        *uuid.UUID `json:"file_id,omitempty"`
	FolderID      *uuid.UUID `json:"folder_id,omitempty"`
	UserID        uuid.UUID  `json:"user_id"`
	SharedWithID  *uuid.UUID `json:"shared_with_id"`
	Token         string     `json:"token"`
	PasswordHash  *string    `json:"-"`
	Permission    string     `json:"permission"`
	IsPublic      bool       `json:"is_public"`
	ExpiresAt     *time.Time `json:"expires_at"`
	ViewCount     int        `json:"view_count"`
	DownloadCount int        `json:"download_count"`
	RevokedAt     *time.Time `json:"revoked_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (s *Share) IsRevoked() bool {
	return s.RevokedAt != nil
}

func (s *Share) IsExpired() bool {
	return s.ExpiresAt != nil && time.Now().After(*s.ExpiresAt)
}

func (s *Share) HasPassword() bool {
	return s.PasswordHash != nil && *s.PasswordHash != ""
}

func (s *Share) IsAccessible() bool {
	return !s.IsRevoked() && !s.IsExpired()
}

// IsFolder return true kalau ini folder share.
func (s *Share) IsFolder() bool {
	return s.FolderID != nil
}

// IsFile return true kalau ini file share.
func (s *Share) IsFile() bool {
	return s.FileID != nil
}
