package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FileRepository struct {
	pool *pgxpool.Pool
}

func NewFileRepository(pool *pgxpool.Pool) *FileRepository {
	return &FileRepository{pool: pool}
}

const fileColumns = `id, user_id, folder_id, filename, original_name, size, mime_type,
	extension, checksum, storage_path, thumbnail_path, metadata, deleted_at,
	created_at, updated_at`

func scanFile(row pgx.Row) (*models.File, error) {
	var f models.File
	var metadataRaw []byte
	err := row.Scan(&f.ID, &f.UserID, &f.FolderID, &f.Filename, &f.OriginalName,
		&f.Size, &f.MimeType, &f.Extension, &f.Checksum, &f.StoragePath,
		&f.ThumbnailPath, &metadataRaw, &f.DeletedAt, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(metadataRaw) > 0 {
		_ = json.Unmarshal(metadataRaw, &f.Metadata)
	}
	return &f, nil
}

// Create insert file dan increment storage_used user (transactional).
// Return ErrQuotaExceeded jika quota tidak cukup.
func (r *FileRepository) Create(ctx context.Context, f *models.File) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Check quota
	var storageUsed, storageQuota int64
	err = tx.QueryRow(ctx,
		`SELECT storage_used, storage_quota FROM users WHERE id = $1 FOR UPDATE`,
		f.UserID,
	).Scan(&storageUsed, &storageQuota)
	if err != nil {
		return err
	}

	if storageUsed+f.Size > storageQuota {
		return ErrQuotaExceeded
	}

	metadataJSON, _ := json.Marshal(f.Metadata)
	if metadataJSON == nil {
		metadataJSON = []byte("{}")
	}

	// Insert file
	err = tx.QueryRow(ctx, `
		INSERT INTO files (user_id, folder_id, filename, original_name, size,
			mime_type, extension, checksum, storage_path, thumbnail_path, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at`,
		f.UserID, f.FolderID, f.Filename, f.OriginalName, f.Size,
		f.MimeType, f.Extension, f.Checksum, f.StoragePath, f.ThumbnailPath,
		metadataJSON,
	).Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return err
	}

	// Update storage_used
	_, err = tx.Exec(ctx,
		`UPDATE users SET storage_used = storage_used + $1 WHERE id = $2`,
		f.Size, f.UserID,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// ErrQuotaExceeded dikembalikan saat quota tidak cukup.
var ErrQuotaExceeded = errors.New("storage quota exceeded")

// GetByID return file by ID, must milik user.
// includeDeleted: true untuk akses file di trash.
func (r *FileRepository) GetByID(ctx context.Context, userID, fileID uuid.UUID, includeDeleted bool) (*models.File, error) {
	deletedFilter := "AND deleted_at IS NULL"
	if includeDeleted {
		deletedFilter = ""
	}
	query := `SELECT ` + fileColumns + ` FROM files WHERE id = $1 AND user_id = $2 ` + deletedFilter
	return scanFile(r.pool.QueryRow(ctx, query, fileID, userID))
}

// ListByFolder return file di folder tertentu (NULL = root).
type ListFilesParams struct {
	UserID   uuid.UUID
	FolderID *uuid.UUID
	Sort     string // name, size, created_at, updated_at
	Order    string // asc, desc
	Limit    int
	Offset   int
}

func (r *FileRepository) ListByFolder(ctx context.Context, p ListFilesParams) ([]models.File, int, error) {
	// Validate sort
	sortCol := "filename"
	switch p.Sort {
	case "size":
		sortCol = "size"
	case "created_at":
		sortCol = "created_at"
	case "updated_at":
		sortCol = "updated_at"
	}
	order := "ASC"
	if p.Order == "desc" {
		order = "DESC"
	}

	// Count
	var total int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM files
		WHERE user_id = $1 AND folder_id IS NOT DISTINCT FROM $2 AND deleted_at IS NULL`,
		p.UserID, p.FolderID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT %s FROM files
		WHERE user_id = $1 AND folder_id IS NOT DISTINCT FROM $2 AND deleted_at IS NULL
		ORDER BY %s %s LIMIT $3 OFFSET $4`, fileColumns, sortCol, order)

	rows, err := r.pool.Query(ctx, query, p.UserID, p.FolderID, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, *f)
	}
	return files, total, rows.Err()
}

// ExistsByNameInFolder cek apakah file dengan nama tsb ada di folder.
func (r *FileRepository) ExistsByNameInFolder(ctx context.Context, userID uuid.UUID, folderID *uuid.UUID, name string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM files
			WHERE user_id = $1 AND folder_id IS NOT DISTINCT FROM $2
			  AND filename = $3 AND deleted_at IS NULL
		)`, userID, folderID, name).Scan(&exists)
	return exists, err
}

// UpdateName rename file.
func (r *FileRepository) UpdateName(ctx context.Context, userID, fileID uuid.UUID, newName string) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE files SET filename = $3 WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		fileID, userID, newName)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateFolder pindah file ke folder lain.
func (r *FileRepository) UpdateFolder(ctx context.Context, userID, fileID uuid.UUID, newFolderID *uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE files SET folder_id = $3 WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		fileID, userID, newFolderID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateThumbnail set thumbnail path setelah generate.
func (r *FileRepository) UpdateThumbnail(ctx context.Context, fileID uuid.UUID, thumbPath string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE files SET thumbnail_path = $2 WHERE id = $1`, fileID, thumbPath)
	return err
}

// SoftDelete tandai file sebagai deleted (masuk trash).
func (r *FileRepository) SoftDelete(ctx context.Context, userID, fileID uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE files SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		fileID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetThumbnailPath sama dengan UpdateThumbnail (alias untuk readability).
func (r *FileRepository) SetThumbnailPath(ctx context.Context, fileID uuid.UUID, path string) error {
	return r.UpdateThumbnail(ctx, fileID, path)
}

// =============================================================================
// Trash operations
// =============================================================================

// ListTrashed list file yang ada di trash (deleted_at IS NOT NULL).
func (r *FileRepository) ListTrashed(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.File, int, error) {
	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM files WHERE user_id = $1 AND deleted_at IS NOT NULL`,
		userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + fileColumns + ` FROM files
		WHERE user_id = $1 AND deleted_at IS NOT NULL
		ORDER BY deleted_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, *f)
	}
	return files, total, rows.Err()
}

// Restore set deleted_at = NULL untuk file di trash.
func (r *FileRepository) Restore(ctx context.Context, userID, fileID uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx,
		`UPDATE files SET deleted_at = NULL WHERE id = $1 AND user_id = $2 AND deleted_at IS NOT NULL`,
		fileID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// PermanentDelete hapus file dari DB & decrement storage_used.
// Caller bertanggung jawab hapus file fisik dari storage.
// Return path file yang dihapus (untuk cleanup di service layer).
func (r *FileRepository) PermanentDelete(ctx context.Context, userID, fileID uuid.UUID) (storagePath string, thumbnailPath *string, size int64, err error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", nil, 0, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`SELECT storage_path, thumbnail_path, size FROM files
		WHERE id = $1 AND user_id = $2`,
		fileID, userID,
	).Scan(&storagePath, &thumbnailPath, &size)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, 0, ErrNotFound
		}
		return "", nil, 0, err
	}

	_, err = tx.Exec(ctx, `DELETE FROM files WHERE id = $1`, fileID)
	if err != nil {
		return "", nil, 0, err
	}

	_, err = tx.Exec(ctx,
		`UPDATE users SET storage_used = GREATEST(0, storage_used - $1) WHERE id = $2`,
		size, userID)
	if err != nil {
		return "", nil, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", nil, 0, err
	}
	return storagePath, thumbnailPath, size, nil
}

// ListExpiredTrash return file di trash yang sudah lebih dari N hari.
// Untuk cron auto-cleanup.
func (r *FileRepository) ListExpiredTrash(ctx context.Context, retentionDays int, limit int) ([]models.File, error) {
	query := `SELECT ` + fileColumns + ` FROM files
		WHERE deleted_at IS NOT NULL
		  AND deleted_at < NOW() - ($1 || ' days')::interval
		LIMIT $2`
	rows, err := r.pool.Query(ctx, query, retentionDays, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		files = append(files, *f)
	}
	return files, rows.Err()
}

// =============================================================================
// Search
// =============================================================================

// SearchParams parameter untuk search.
type SearchParams struct {
	UserID     uuid.UUID
	Query      string     // keyword
	MimePrefix string     // e.g. "image/" untuk filter type
	FolderID   *uuid.UUID // search di folder tertentu
	DateFrom   *time.Time
	DateTo     *time.Time
	SizeMin    *int64
	SizeMax    *int64
	Limit      int
	Offset     int
}

// Search file dengan fuzzy match (trigram). Filter optional.
func (r *FileRepository) Search(ctx context.Context, p SearchParams) ([]models.File, int, error) {
	conditions := []string{"user_id = $1", "deleted_at IS NULL"}
	args := []any{p.UserID}
	idx := 2

	if p.Query != "" {
		// Hybrid: ILIKE untuk substring match + word_similarity untuk fuzzy/typo
		// word_similarity lebih akurat dari similarity untuk partial match
		conditions = append(conditions,
			"(filename ILIKE $"+strconv.Itoa(idx)+
				" OR word_similarity($"+strconv.Itoa(idx+1)+", filename) > 0.3)")
		args = append(args, "%"+p.Query+"%", p.Query)
		idx += 2
	}
	if p.MimePrefix != "" {
		conditions = append(conditions, "mime_type LIKE $"+strconv.Itoa(idx))
		args = append(args, p.MimePrefix+"%")
		idx++
	}
	if p.FolderID != nil {
		conditions = append(conditions, "folder_id = $"+strconv.Itoa(idx))
		args = append(args, *p.FolderID)
		idx++
	}
	if p.DateFrom != nil {
		conditions = append(conditions, "created_at >= $"+strconv.Itoa(idx))
		args = append(args, *p.DateFrom)
		idx++
	}
	if p.DateTo != nil {
		conditions = append(conditions, "created_at <= $"+strconv.Itoa(idx))
		args = append(args, *p.DateTo)
		idx++
	}
	if p.SizeMin != nil {
		conditions = append(conditions, "size >= $"+strconv.Itoa(idx))
		args = append(args, *p.SizeMin)
		idx++
	}
	if p.SizeMax != nil {
		conditions = append(conditions, "size <= $"+strconv.Itoa(idx))
		args = append(args, *p.SizeMax)
		idx++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count
	var total int
	countQuery := "SELECT COUNT(*) FROM files WHERE " + whereClause
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// List
	orderBy := "ORDER BY created_at DESC"
	if p.Query != "" {
		// Pakai $3 karena query sekarang menempati $2 (ILIKE) dan $3 (trigram)
		orderBy = "ORDER BY similarity(filename, $3) DESC, created_at DESC"
	}

	listQuery := "SELECT " + fileColumns + " FROM files WHERE " + whereClause + " " +
		orderBy + " LIMIT $" + strconv.Itoa(idx) + " OFFSET $" + strconv.Itoa(idx+1)
	args = append(args, p.Limit, p.Offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var files []models.File
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, *f)
	}
	return files, total, rows.Err()
}
