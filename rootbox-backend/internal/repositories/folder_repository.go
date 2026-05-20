package repositories

import (
	"context"
	"errors"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type FolderRepository struct {
	pool *pgxpool.Pool
}

func NewFolderRepository(pool *pgxpool.Pool) *FolderRepository {
	return &FolderRepository{pool: pool}
}

const folderColumns = `id, user_id, parent_id, name, path, deleted_at, created_at, updated_at`

func scanFolder(row pgx.Row) (*models.Folder, error) {
	var f models.Folder
	err := row.Scan(&f.ID, &f.UserID, &f.ParentID, &f.Name, &f.Path,
		&f.DeletedAt, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

// Create insert folder. Return ErrDuplicate jika nama sudah ada di parent yang sama.
func (r *FolderRepository) Create(ctx context.Context, f *models.Folder) error {
	query := `
		INSERT INTO folders (user_id, parent_id, name, path)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query, f.UserID, f.ParentID, f.Name, f.Path).
		Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &ErrDuplicate{Field: "name"}
		}
		return err
	}
	return nil
}

// GetByID return folder by ID & user (memastikan ownership).
func (r *FolderRepository) GetByID(ctx context.Context, userID, folderID uuid.UUID) (*models.Folder, error) {
	query := `SELECT ` + folderColumns + ` FROM folders WHERE id = $1 AND user_id = $2`
	return scanFolder(r.pool.QueryRow(ctx, query, folderID, userID))
}

// ListByParent return subfolder dari parent (NULL = root).
// includeDeleted: true untuk listing trash, false untuk listing normal.
func (r *FolderRepository) ListByParent(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, includeDeleted bool) ([]models.Folder, error) {
	deletedFilter := "AND deleted_at IS NULL"
	if includeDeleted {
		deletedFilter = ""
	}

	query := `
		SELECT ` + folderColumns + `,
			(SELECT COUNT(*) FROM files WHERE folder_id = folders.id AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM folders f2 WHERE f2.parent_id = folders.id AND f2.deleted_at IS NULL)
		FROM folders
		WHERE user_id = $1 AND parent_id IS NOT DISTINCT FROM $2 ` + deletedFilter + `
		ORDER BY name`

	rows, err := r.pool.Query(ctx, query, userID, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []models.Folder
	for rows.Next() {
		var f models.Folder
		var filesCount, subfoldersCount int
		err := rows.Scan(&f.ID, &f.UserID, &f.ParentID, &f.Name, &f.Path,
			&f.DeletedAt, &f.CreatedAt, &f.UpdatedAt,
			&filesCount, &subfoldersCount)
		if err != nil {
			return nil, err
		}
		f.FilesCount = &filesCount
		f.SubfoldersCount = &subfoldersCount
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

// ExistsByNameInParent cek apakah folder dengan nama tertentu ada di parent.
func (r *FolderRepository) ExistsByNameInParent(ctx context.Context, userID uuid.UUID, parentID *uuid.UUID, name string) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS(
			SELECT 1 FROM folders
			WHERE user_id = $1 AND parent_id IS NOT DISTINCT FROM $2
			  AND name = $3 AND deleted_at IS NULL
		)`
	err := r.pool.QueryRow(ctx, query, userID, parentID, name).Scan(&exists)
	return exists, err
}

// UpdateName rename folder + update path-nya & semua descendant.
func (r *FolderRepository) UpdateName(ctx context.Context, userID, folderID uuid.UUID, newName, newPath string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Get old path
	var oldPath string
	err = tx.QueryRow(ctx,
		`SELECT path FROM folders WHERE id = $1 AND user_id = $2`,
		folderID, userID,
	).Scan(&oldPath)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	// Update folder
	_, err = tx.Exec(ctx,
		`UPDATE folders SET name = $3, path = $4 WHERE id = $1 AND user_id = $2`,
		folderID, userID, newName, newPath,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &ErrDuplicate{Field: "name"}
		}
		return err
	}

	// Update descendants paths
	_, err = tx.Exec(ctx, `
		UPDATE folders
		SET path = $3 || SUBSTRING(path FROM LENGTH($2) + 1)
		WHERE user_id = $1 AND path LIKE $2 || '/%'`,
		userID, oldPath, newPath,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// UpdateParent move folder ke parent baru, update path semua descendant.
func (r *FolderRepository) UpdateParent(ctx context.Context, userID, folderID uuid.UUID, newParentID *uuid.UUID, newPath string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var oldPath string
	err = tx.QueryRow(ctx,
		`SELECT path FROM folders WHERE id = $1 AND user_id = $2`,
		folderID, userID,
	).Scan(&oldPath)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	_, err = tx.Exec(ctx,
		`UPDATE folders SET parent_id = $3, path = $4 WHERE id = $1 AND user_id = $2`,
		folderID, userID, newParentID, newPath,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &ErrDuplicate{Field: "name"}
		}
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE folders
		SET path = $3 || SUBSTRING(path FROM LENGTH($2) + 1)
		WHERE user_id = $1 AND path LIKE $2 || '/%'`,
		userID, oldPath, newPath,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// SoftDelete tandai folder + semua subfolder + files-nya sebagai deleted.
func (r *FolderRepository) SoftDelete(ctx context.Context, userID, folderID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Get folder path for cascade delete
	var path string
	err = tx.QueryRow(ctx,
		`SELECT path FROM folders WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`,
		folderID, userID,
	).Scan(&path)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	// Soft delete folder + descendants
	_, err = tx.Exec(ctx, `
		UPDATE folders SET deleted_at = NOW()
		WHERE user_id = $1 AND deleted_at IS NULL
		  AND (id = $2 OR path LIKE $3 || '/%')`,
		userID, folderID, path)
	if err != nil {
		return err
	}

	// Soft delete files di folder ini & descendants
	_, err = tx.Exec(ctx, `
		UPDATE files SET deleted_at = NOW()
		WHERE user_id = $1 AND deleted_at IS NULL
		  AND folder_id IN (
			SELECT id FROM folders
			WHERE user_id = $1 AND (id = $2 OR path LIKE $3 || '/%')
		  )`,
		userID, folderID, path)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// GetBreadcrumb return chain dari root ke folder tsb.
func (r *FolderRepository) GetBreadcrumb(ctx context.Context, userID, folderID uuid.UUID) ([]models.Folder, error) {
	query := `
		WITH RECURSIVE chain AS (
			SELECT ` + folderColumns + `, 0 AS depth
			FROM folders WHERE id = $1 AND user_id = $2
			UNION ALL
			SELECT f.id, f.user_id, f.parent_id, f.name, f.path, f.deleted_at,
				f.created_at, f.updated_at, c.depth + 1
			FROM folders f INNER JOIN chain c ON f.id = c.parent_id
			WHERE f.user_id = $2
		)
		SELECT id, user_id, parent_id, name, path, deleted_at, created_at, updated_at
		FROM chain ORDER BY depth DESC`
	rows, err := r.pool.Query(ctx, query, folderID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var folders []models.Folder
	for rows.Next() {
		var f models.Folder
		err := rows.Scan(&f.ID, &f.UserID, &f.ParentID, &f.Name, &f.Path,
			&f.DeletedAt, &f.CreatedAt, &f.UpdatedAt)
		if err != nil {
			return nil, err
		}
		folders = append(folders, f)
	}
	return folders, rows.Err()
}

// IsDescendantOf cek apakah candidateID adalah descendant dari folderID.
// Penting untuk cegah move folder ke dalam dirinya sendiri / child-nya.
func (r *FolderRepository) IsDescendantOf(ctx context.Context, userID, folderID, candidateID uuid.UUID) (bool, error) {
	var exists bool
	query := `
		WITH RECURSIVE descendants AS (
			SELECT id FROM folders WHERE id = $1 AND user_id = $3
			UNION ALL
			SELECT f.id FROM folders f
			INNER JOIN descendants d ON f.parent_id = d.id
			WHERE f.user_id = $3
		)
		SELECT EXISTS(SELECT 1 FROM descendants WHERE id = $2)`
	err := r.pool.QueryRow(ctx, query, folderID, candidateID, userID).Scan(&exists)
	return exists, err
}
