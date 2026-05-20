package models

import (
	"time"

	"github.com/google/uuid"
)

// Folder represents folder hierarchy.
type Folder struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	ParentID  *uuid.UUID `json:"parent_id"`
	Name      string     `json:"name"`
	Path      string     `json:"path"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	// Computed (optional)
	FilesCount      *int `json:"files_count,omitempty"`
	SubfoldersCount *int `json:"subfolders_count,omitempty"`
}

// IsDeleted return true jika folder soft-deleted (di trash).
func (f *Folder) IsDeleted() bool {
	return f.DeletedAt != nil
}
