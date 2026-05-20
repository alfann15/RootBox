package services

import (
	"context"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/google/uuid"
)

type SearchService struct {
	files *repositories.FileRepository
}

func NewSearchService(files *repositories.FileRepository) *SearchService {
	return &SearchService{files: files}
}

// SearchInput input untuk search files.
type SearchInput struct {
	UserID   uuid.UUID
	Query    string
	Type     string // image, video, audio, document, archive, other
	FolderID *uuid.UUID
	DateFrom *time.Time
	DateTo   *time.Time
	SizeMin  *int64
	SizeMax  *int64
	Page     int
	PerPage  int
}

// Search files dengan fuzzy filename match + filter optional.
func (s *SearchService) Search(ctx context.Context, in SearchInput) ([]models.File, int, error) {
	if in.Page < 1 {
		in.Page = 1
	}
	if in.PerPage < 1 || in.PerPage > 100 {
		in.PerPage = 20
	}

	mimePrefix := mapTypeToMimePrefix(in.Type)

	return s.files.Search(ctx, repositories.SearchParams{
		UserID:     in.UserID,
		Query:      strings.TrimSpace(in.Query),
		MimePrefix: mimePrefix,
		FolderID:   in.FolderID,
		DateFrom:   in.DateFrom,
		DateTo:     in.DateTo,
		SizeMin:    in.SizeMin,
		SizeMax:    in.SizeMax,
		Limit:      in.PerPage,
		Offset:     (in.Page - 1) * in.PerPage,
	})
}

// mapTypeToMimePrefix konversi 'image' → 'image/', dll.
func mapTypeToMimePrefix(t string) string {
	switch strings.ToLower(t) {
	case utils.CategoryImage:
		return "image/"
	case utils.CategoryVideo:
		return "video/"
	case utils.CategoryAudio:
		return "audio/"
	case utils.CategoryText:
		return "text/"
	}
	return ""
}
