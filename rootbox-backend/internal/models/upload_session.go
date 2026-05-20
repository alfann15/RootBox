package models

import (
	"time"

	"github.com/google/uuid"
)

// Upload session status constants.
const (
	UploadStatusPending   = "pending"
	UploadStatusUploading = "uploading"
	UploadStatusCompleted = "completed"
	UploadStatusFailed    = "failed"
	UploadStatusCancelled = "cancelled"
)

// UploadSession track chunked upload progress.
type UploadSession struct {
	ID              uuid.UUID  `json:"id"`
	UserID          uuid.UUID  `json:"user_id"`
	FolderID        *uuid.UUID `json:"folder_id"`
	Filename        string     `json:"filename"`
	Size            int64      `json:"size"`
	MimeType        *string    `json:"mime_type,omitempty"`
	ChunkSize       int        `json:"chunk_size"`
	TotalChunks     int        `json:"total_chunks"`
	UploadedChunks  []int      `json:"uploaded_chunks"`
	Status          string     `json:"status"`
	StorageTempPath string     `json:"-"`
	ExpiresAt       time.Time  `json:"expires_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// IsExpired cek apakah session sudah expired.
func (s *UploadSession) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsActive return true jika session bisa di-upload.
func (s *UploadSession) IsActive() bool {
	return (s.Status == UploadStatusPending || s.Status == UploadStatusUploading) && !s.IsExpired()
}

// UploadedChunkCount return jumlah chunk yang sudah ter-upload.
func (s *UploadSession) UploadedChunkCount() int {
	return len(s.UploadedChunks)
}

// HasChunk cek apakah chunk number sudah pernah di-upload.
func (s *UploadSession) HasChunk(n int) bool {
	for _, c := range s.UploadedChunks {
		if c == n {
			return true
		}
	}
	return false
}

// IsComplete cek apakah semua chunks sudah ter-upload.
func (s *UploadSession) IsComplete() bool {
	return len(s.UploadedChunks) == s.TotalChunks
}
