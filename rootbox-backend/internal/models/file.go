package models

import (
	"time"

	"github.com/google/uuid"
)

// File metadata di tabel files.
type File struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	FolderID      *uuid.UUID `json:"folder_id"`
	Filename      string     `json:"filename"`
	OriginalName  string     `json:"original_name"`
	Size          int64      `json:"size"`
	MimeType      string     `json:"mime_type"`
	Extension     *string    `json:"extension,omitempty"`
	Checksum      string     `json:"checksum"`
	StoragePath   string     `json:"-"`
	ThumbnailPath *string    `json:"-"`
	Metadata      map[string]any `json:"metadata,omitempty"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (f *File) IsDeleted() bool {
	return f.DeletedAt != nil
}

func (f *File) HasThumbnail() bool {
	return f.ThumbnailPath != nil && *f.ThumbnailPath != ""
}
