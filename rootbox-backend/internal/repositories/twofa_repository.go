package repositories

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TwoFARepository struct {
	pool *pgxpool.Pool
}

func NewTwoFARepository(pool *pgxpool.Pool) *TwoFARepository {
	return &TwoFARepository{pool: pool}
}

// GetByUserID return 2FA setup user. Return ErrNotFound kalau user belum setup 2FA.
func (r *TwoFARepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*models.User2FA, error) {
	query := `SELECT user_id, secret, enabled, backup_codes, enabled_at, last_used_at, created_at
		FROM user_2fa WHERE user_id = $1`

	var u models.User2FA
	var codesRaw []byte
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&u.UserID, &u.Secret, &u.Enabled, &codesRaw,
		&u.EnabledAt, &u.LastUsedAt, &u.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(codesRaw) > 0 {
		_ = json.Unmarshal(codesRaw, &u.BackupCodes)
	}
	return &u, nil
}

// Upsert insert atau update 2FA setup.
func (r *TwoFARepository) Upsert(ctx context.Context, u *models.User2FA) error {
	codesJSON, _ := json.Marshal(u.BackupCodes)
	if codesJSON == nil {
		codesJSON = []byte("[]")
	}

	query := `
		INSERT INTO user_2fa (user_id, secret, enabled, backup_codes, enabled_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			secret = EXCLUDED.secret,
			enabled = EXCLUDED.enabled,
			backup_codes = EXCLUDED.backup_codes,
			enabled_at = EXCLUDED.enabled_at`
	_, err := r.pool.Exec(ctx, query,
		u.UserID, u.Secret, u.Enabled, codesJSON, u.EnabledAt,
	)
	return err
}

// Delete remove 2FA setup user (disable & hapus secret).
func (r *TwoFARepository) Delete(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM user_2fa WHERE user_id = $1`, userID)
	return err
}

// UpdateBackupCodes update sisa backup codes (dipakai saat backup code dipakai).
func (r *TwoFARepository) UpdateBackupCodes(ctx context.Context, userID uuid.UUID, codes []string) error {
	codesJSON, _ := json.Marshal(codes)
	if codesJSON == nil {
		codesJSON = []byte("[]")
	}
	_, err := r.pool.Exec(ctx,
		`UPDATE user_2fa SET backup_codes = $2, last_used_at = NOW() WHERE user_id = $1`,
		userID, codesJSON,
	)
	return err
}

// MarkUsed update last_used_at.
func (r *TwoFARepository) MarkUsed(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE user_2fa SET last_used_at = NOW() WHERE user_id = $1`, userID,
	)
	return err
}
