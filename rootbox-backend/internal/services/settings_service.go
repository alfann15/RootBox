package services

import (
	"context"
	"sync"

	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/google/uuid"
)

type SettingsService struct {
	repo *repositories.SettingsRepository

	mu    sync.RWMutex
	cache map[string]any
}

func NewSettingsService(repo *repositories.SettingsRepository) *SettingsService {
	return &SettingsService{repo: repo, cache: map[string]any{}}
}

// Load isi cache dari DB (dipanggil saat startup).
func (s *SettingsService) Load(ctx context.Context) error {
	settings, err := s.repo.GetAll(ctx)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.cache = settings
	s.mu.Unlock()
	return nil
}

// GetAll return semua settings.
func (s *SettingsService) GetAll(ctx context.Context) (map[string]any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Return copy
	out := make(map[string]any, len(s.cache))
	for k, v := range s.cache {
		out[k] = v
	}
	return out, nil
}

// Get value untuk key tertentu (dari cache).
func (s *SettingsService) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.cache[key]
	return v, ok
}

// Update batch update settings (admin).
func (s *SettingsService) Update(ctx context.Context, updates map[string]any, updatedBy *uuid.UUID) error {
	if err := s.repo.SetMany(ctx, updates, updatedBy); err != nil {
		return err
	}
	// Refresh cache
	return s.Load(ctx)
}
