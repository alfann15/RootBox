package repositories

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SettingsRepository struct {
	pool *pgxpool.Pool
}

func NewSettingsRepository(pool *pgxpool.Pool) *SettingsRepository {
	return &SettingsRepository{pool: pool}
}

// GetAll return semua settings sebagai map[key]value.
// Value di-decode dari JSONB ke any.
func (r *SettingsRepository) GetAll(ctx context.Context) (map[string]any, error) {
	rows, err := r.pool.Query(ctx, `SELECT key, value FROM system_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	settings := map[string]any{}
	for rows.Next() {
		var key string
		var raw []byte
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		var v any
		_ = json.Unmarshal(raw, &v)
		settings[key] = v
	}
	return settings, rows.Err()
}

// Get return value untuk key tertentu.
func (r *SettingsRepository) Get(ctx context.Context, key string) (any, error) {
	var raw []byte
	err := r.pool.QueryRow(ctx, `SELECT value FROM system_settings WHERE key = $1`, key).Scan(&raw)
	if err != nil {
		return nil, err
	}
	var v any
	_ = json.Unmarshal(raw, &v)
	return v, nil
}

// Set update value untuk key (upsert).
func (r *SettingsRepository) Set(ctx context.Context, key string, value any, updatedBy *uuid.UUID) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_by, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (key) DO UPDATE SET
			value = EXCLUDED.value,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		key, raw, updatedBy)
	return err
}

// SetMany update multiple settings sekaligus.
func (r *SettingsRepository) SetMany(ctx context.Context, updates map[string]any, updatedBy *uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for key, value := range updates {
		raw, err := json.Marshal(value)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO system_settings (key, value, updated_by, updated_at)
			VALUES ($1, $2, $3, NOW())
			ON CONFLICT (key) DO UPDATE SET
				value = EXCLUDED.value,
				updated_by = EXCLUDED.updated_by,
				updated_at = NOW()`,
			key, raw, updatedBy)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
