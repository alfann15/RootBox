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

type UploadSessionRepository struct {
	pool *pgxpool.Pool
}

func NewUploadSessionRepository(pool *pgxpool.Pool) *UploadSessionRepository {
	return &UploadSessionRepository{pool: pool}
}

func (r *UploadSessionRepository) Create(ctx context.Context, s *models.UploadSession) error {
	chunksJSON, _ := json.Marshal(s.UploadedChunks)
	if chunksJSON == nil {
		chunksJSON = []byte("[]")
	}
	query := `
		INSERT INTO upload_sessions (user_id, folder_id, filename, size, mime_type,
			chunk_size, total_chunks, uploaded_chunks, status, storage_temp_path, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		s.UserID, s.FolderID, s.Filename, s.Size, s.MimeType,
		s.ChunkSize, s.TotalChunks, chunksJSON, s.Status, s.StorageTempPath, s.ExpiresAt,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *UploadSessionRepository) GetByID(ctx context.Context, userID, id uuid.UUID) (*models.UploadSession, error) {
	query := `
		SELECT id, user_id, folder_id, filename, size, mime_type, chunk_size,
			total_chunks, uploaded_chunks, status, storage_temp_path,
			expires_at, completed_at, created_at
		FROM upload_sessions WHERE id = $1 AND user_id = $2`

	var s models.UploadSession
	var chunksRaw []byte
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&s.ID, &s.UserID, &s.FolderID, &s.Filename, &s.Size, &s.MimeType,
		&s.ChunkSize, &s.TotalChunks, &chunksRaw, &s.Status, &s.StorageTempPath,
		&s.ExpiresAt, &s.CompletedAt, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(chunksRaw) > 0 {
		_ = json.Unmarshal(chunksRaw, &s.UploadedChunks)
	}
	return &s, nil
}

// AddChunk record chunk number sebagai uploaded.
// Pakai jsonb operation di PostgreSQL untuk atomic update.
func (r *UploadSessionRepository) AddChunk(ctx context.Context, id uuid.UUID, chunkNumber int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE upload_sessions
		SET uploaded_chunks = (
			SELECT jsonb_agg(DISTINCT v ORDER BY v)
			FROM jsonb_array_elements(uploaded_chunks || to_jsonb($2::int)) AS t(v)
		),
		status = 'uploading'
		WHERE id = $1`, id, chunkNumber)
	return err
}

func (r *UploadSessionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	completedClause := ""
	if status == models.UploadStatusCompleted {
		completedClause = ", completed_at = NOW()"
	}
	_, err := r.pool.Exec(ctx,
		`UPDATE upload_sessions SET status = $2`+completedClause+` WHERE id = $1`,
		id, status)
	return err
}

func (r *UploadSessionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM upload_sessions WHERE id = $1`, id)
	return err
}

// ListExpired return list session yang sudah expired & belum complete.
// Untuk cron cleanup.
func (r *UploadSessionRepository) ListExpired(ctx context.Context) ([]models.UploadSession, error) {
	query := `
		SELECT id, user_id, folder_id, filename, size, mime_type, chunk_size,
			total_chunks, uploaded_chunks, status, storage_temp_path,
			expires_at, completed_at, created_at
		FROM upload_sessions
		WHERE expires_at < NOW() AND status IN ('pending', 'uploading')
		LIMIT 100`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []models.UploadSession
	for rows.Next() {
		var s models.UploadSession
		var chunksRaw []byte
		err := rows.Scan(
			&s.ID, &s.UserID, &s.FolderID, &s.Filename, &s.Size, &s.MimeType,
			&s.ChunkSize, &s.TotalChunks, &chunksRaw, &s.Status, &s.StorageTempPath,
			&s.ExpiresAt, &s.CompletedAt, &s.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if len(chunksRaw) > 0 {
			_ = json.Unmarshal(chunksRaw, &s.UploadedChunks)
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
