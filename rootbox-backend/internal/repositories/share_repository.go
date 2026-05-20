package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShareRepository struct {
	pool *pgxpool.Pool
}

func NewShareRepository(pool *pgxpool.Pool) *ShareRepository {
	return &ShareRepository{pool: pool}
}

const shareColumns = `id, file_id, folder_id, user_id, shared_with_id, token, password_hash,
	permission, is_public, expires_at, view_count, download_count,
	revoked_at, created_at, updated_at`

func scanShare(row pgx.Row) (*models.Share, error) {
	var s models.Share
	err := row.Scan(&s.ID, &s.FileID, &s.FolderID, &s.UserID, &s.SharedWithID, &s.Token,
		&s.PasswordHash, &s.Permission, &s.IsPublic, &s.ExpiresAt,
		&s.ViewCount, &s.DownloadCount, &s.RevokedAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

// Create insert share baru.
func (r *ShareRepository) Create(ctx context.Context, s *models.Share) error {
	query := `
		INSERT INTO shares (file_id, folder_id, user_id, shared_with_id, token, password_hash,
			permission, is_public, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, view_count, download_count, created_at, updated_at`
	return r.pool.QueryRow(ctx, query,
		s.FileID, s.FolderID, s.UserID, s.SharedWithID, s.Token, s.PasswordHash,
		s.Permission, s.IsPublic, s.ExpiresAt,
	).Scan(&s.ID, &s.ViewCount, &s.DownloadCount, &s.CreatedAt, &s.UpdatedAt)
}

func (r *ShareRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*models.Share, error) {
	query := `SELECT ` + shareColumns + ` FROM shares WHERE id = $1 AND user_id = $2`
	return scanShare(r.pool.QueryRow(ctx, query, id, userID))
}

func (r *ShareRepository) GetByToken(ctx context.Context, token string) (*models.Share, error) {
	query := `SELECT ` + shareColumns + ` FROM shares WHERE token = $1`
	return scanShare(r.pool.QueryRow(ctx, query, token))
}

func (r *ShareRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Share, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM shares WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + shareColumns + ` FROM shares
		WHERE user_id = $1 AND revoked_at IS NULL
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var shares []models.Share
	for rows.Next() {
		s, err := scanShare(rows)
		if err != nil {
			return nil, 0, err
		}
		shares = append(shares, *s)
	}
	return shares, total, rows.Err()
}

func (r *ShareRepository) Update(ctx context.Context, userID, shareID uuid.UUID, expiresAt *time.Time, passwordHash *string, permission *string) error {
	query := `
		UPDATE shares SET
			expires_at = COALESCE($3, expires_at),
			password_hash = COALESCE($4, password_hash),
			permission = COALESCE($5, permission)
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`
	cmd, err := r.pool.Exec(ctx, query, shareID, userID, expiresAt, passwordHash, permission)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ShareRepository) Revoke(ctx context.Context, userID, shareID uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE shares SET revoked_at = NOW() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		shareID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ShareRepository) IncrementView(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE shares SET view_count = view_count + 1 WHERE id = $1`, id)
	return err
}

func (r *ShareRepository) IncrementDownload(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE shares SET download_count = download_count + 1 WHERE id = $1`, id)
	return err
}
