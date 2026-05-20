package repositories

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound dikembalikan saat record tidak ditemukan.
var ErrNotFound = errors.New("record not found")

// ErrDuplicate dikembalikan saat unique constraint violation.
type ErrDuplicate struct {
	Field string
}

func (e *ErrDuplicate) Error() string { return "duplicate: " + e.Field }

// UserRepository menyediakan operasi CRUD untuk User.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository membuat repository baru.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = `id, username, email, password_hash, full_name, avatar_url,
		role, status, storage_used, storage_quota, failed_login_count,
		locked_until, last_login_at, last_login_ip, created_at, updated_at`

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.FullName, &u.AvatarURL,
		&u.Role, &u.Status, &u.StorageUsed, &u.StorageQuota, &u.FailedLoginCount,
		&u.LockedUntil, &u.LastLoginAt, &u.LastLoginIP, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

// Create insert user baru. Return error duplicate jika username/email taken.
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	query := `
		INSERT INTO users (username, email, password_hash, full_name, role, status, storage_quota)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`

	err := r.pool.QueryRow(ctx, query,
		u.Username, u.Email, u.PasswordHash, u.FullName, u.Role, u.Status, u.StorageQuota,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			if strings.Contains(pgErr.ConstraintName, "username") {
				return &ErrDuplicate{Field: "username"}
			}
			if strings.Contains(pgErr.ConstraintName, "email") {
				return &ErrDuplicate{Field: "email"}
			}
			return &ErrDuplicate{Field: "unknown"}
		}
		return err
	}
	return nil
}

// GetByID return user by ID.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE id = $1`
	return scanUser(r.pool.QueryRow(ctx, query, id))
}

// GetByEmail return user by email (case-insensitive).
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE LOWER(email) = LOWER($1)`
	return scanUser(r.pool.QueryRow(ctx, query, email))
}

// GetByUsername return user by username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users WHERE username = $1`
	return scanUser(r.pool.QueryRow(ctx, query, username))
}

// GetByIdentifier return user by email atau username.
// Auto-detect: jika ada '@' diasumsikan email, kalau tidak username.
func (r *UserRepository) GetByIdentifier(ctx context.Context, identifier string) (*models.User, error) {
	query := `SELECT ` + userColumns + ` FROM users
		WHERE LOWER(email) = LOWER($1) OR username = LOWER($1)
		LIMIT 1`
	return scanUser(r.pool.QueryRow(ctx, query, identifier))
}

// UpdateStatus mengubah status user (active, suspended, unverified).
func (r *UserRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET status = $1 WHERE id = $2`, status, id)
	return err
}

// UpdatePassword update password hash dan reset failed_login_count.
func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET password_hash = $1, failed_login_count = 0, locked_until = NULL WHERE id = $2`,
		passwordHash, id,
	)
	return err
}

// UpdateLastLogin update timestamp dan IP login terakhir, reset failed counter.
func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET last_login_at = NOW(),
			last_login_ip = $2,
			failed_login_count = 0,
			locked_until = NULL
		WHERE id = $1`, id, ip)
	return err
}

// IncrementFailedLogin increment counter, lock account jika mencapai threshold.
func (r *UserRepository) IncrementFailedLogin(ctx context.Context, id uuid.UUID, lockThreshold int, lockDuration time.Duration) error {
	query := `
		UPDATE users
		SET failed_login_count = failed_login_count + 1,
			locked_until = CASE
				WHEN failed_login_count + 1 >= $2 THEN NOW() + $3::interval
				ELSE locked_until
			END
		WHERE id = $1`

	_, err := r.pool.Exec(ctx, query, id, lockThreshold,
		lockDuration.String(),
	)
	return err
}

// UpdateProfile update full_name dan/atau avatar_url.
func (r *UserRepository) UpdateProfile(ctx context.Context, id uuid.UUID, fullName *string, avatarURL *string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users
		SET full_name = COALESCE($2, full_name),
			avatar_url = COALESCE($3, avatar_url)
		WHERE id = $1`, id, fullName, avatarURL)
	return err
}

// UpdateAvatar set/clear avatar URL. Pass nil untuk clear.
func (r *UserRepository) UpdateAvatar(ctx context.Context, id uuid.UUID, avatarURL *string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET avatar_url = $2 WHERE id = $1`, id, avatarURL)
	return err
}

// UpdateEmail update email + status (biasanya di-set unverified).
func (r *UserRepository) UpdateEmail(ctx context.Context, id uuid.UUID, email, status string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET email = $2, status = $3 WHERE id = $1`,
		id, email, status,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &ErrDuplicate{Field: "email"}
		}
	}
	return err
}

// =============================================================================
// Admin operations
// =============================================================================

// ListUsersParams parameter untuk list users (admin).
type ListUsersParams struct {
	Status string // active, unverified, suspended, "" = all
	Search string // search di username, email, full_name
	Limit  int
	Offset int
}

// List users dengan filter (admin).
func (r *UserRepository) List(ctx context.Context, p ListUsersParams) ([]models.User, int, error) {
	conditions := []string{"1=1"}
	args := []any{}
	idx := 1

	if p.Status != "" {
		conditions = append(conditions, "status = $"+itoaShort(idx))
		args = append(args, p.Status)
		idx++
	}
	if p.Search != "" {
		conditions = append(conditions,
			"(username ILIKE $"+itoaShort(idx)+
				" OR email ILIKE $"+itoaShort(idx)+
				" OR full_name ILIKE $"+itoaShort(idx)+")")
		args = append(args, "%"+p.Search+"%")
		idx++
	}

	whereClause := strings.Join(conditions, " AND ")

	var total int
	if err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM users WHERE "+whereClause, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := "SELECT " + userColumns + " FROM users WHERE " + whereClause +
		" ORDER BY created_at DESC LIMIT $" + itoaShort(idx) + " OFFSET $" + itoaShort(idx+1)
	args = append(args, p.Limit, p.Offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	return users, total, rows.Err()
}

// UpdateRole admin set role user.
func (r *UserRepository) UpdateRole(ctx context.Context, id uuid.UUID, role string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET role = $2 WHERE id = $1`, id, role)
	return err
}

// UpdateQuota admin update storage quota user.
func (r *UserRepository) UpdateQuota(ctx context.Context, id uuid.UUID, quota int64) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET storage_quota = $2 WHERE id = $1`, id, quota)
	return err
}

// Delete hapus user permanent (akan cascade hapus files, folders, shares, dll).
// Caller bertanggung jawab cleanup file fisik di storage.
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountByStatus return jumlah user per status (untuk analytics).
func (r *UserRepository) CountByStatus(ctx context.Context) (map[string]int, error) {
	query := `SELECT status, COUNT(*) FROM users GROUP BY status`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		counts[status] = count
	}
	return counts, rows.Err()
}

// CountNewSince return jumlah user baru sejak waktu tertentu.
func (r *UserRepository) CountNewSince(ctx context.Context, since time.Time) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE created_at >= $1`, since,
	).Scan(&count)
	return count, err
}

func itoaShort(i int) string {
	if i == 0 {
		return "0"
	}
	out := []byte{}
	for i > 0 {
		out = append([]byte{byte('0' + i%10)}, out...)
		i /= 10
	}
	return string(out)
}
