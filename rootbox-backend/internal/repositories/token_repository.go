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

// =============================================================================
// Email Verification Tokens
// =============================================================================

type EmailVerificationRepository struct {
	pool *pgxpool.Pool
}

func NewEmailVerificationRepository(pool *pgxpool.Pool) *EmailVerificationRepository {
	return &EmailVerificationRepository{pool: pool}
}

// Create insert email verification token baru.
func (r *EmailVerificationRepository) Create(ctx context.Context, t *models.EmailVerificationToken) error {
	query := `
		INSERT INTO email_verification_tokens (user_id, email, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query, t.UserID, t.Email, t.TokenHash, t.ExpiresAt).
		Scan(&t.ID, &t.CreatedAt)
}

// GetByTokenHash cari token by hash.
func (r *EmailVerificationRepository) GetByTokenHash(ctx context.Context, hash string) (*models.EmailVerificationToken, error) {
	query := `
		SELECT id, user_id, email, token_hash, expires_at, verified_at, created_at
		FROM email_verification_tokens WHERE token_hash = $1`
	var t models.EmailVerificationToken
	err := r.pool.QueryRow(ctx, query, hash).Scan(
		&t.ID, &t.UserID, &t.Email, &t.TokenHash, &t.ExpiresAt, &t.VerifiedAt, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

// MarkVerified set verified_at = now.
func (r *EmailVerificationRepository) MarkVerified(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE email_verification_tokens SET verified_at = NOW() WHERE id = $1`, id)
	return err
}

// DeleteByUserID hapus semua token milik user (dipakai saat resend).
func (r *EmailVerificationRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM email_verification_tokens WHERE user_id = $1 AND verified_at IS NULL`,
		userID)
	return err
}

// DeleteExpired hapus token yang sudah expired (untuk cron cleanup).
func (r *EmailVerificationRepository) DeleteExpired(ctx context.Context) (int64, error) {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM email_verification_tokens WHERE expires_at < NOW()`)
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}

// =============================================================================
// Password Reset Tokens
// =============================================================================

type PasswordResetRepository struct {
	pool *pgxpool.Pool
}

func NewPasswordResetRepository(pool *pgxpool.Pool) *PasswordResetRepository {
	return &PasswordResetRepository{pool: pool}
}

func (r *PasswordResetRepository) Create(ctx context.Context, t *models.PasswordResetToken) error {
	query := `
		INSERT INTO password_reset_tokens (user_id, token_hash, expires_at, ip_address)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query, t.UserID, t.TokenHash, t.ExpiresAt, t.IPAddress).
		Scan(&t.ID, &t.CreatedAt)
}

func (r *PasswordResetRepository) GetByTokenHash(ctx context.Context, hash string) (*models.PasswordResetToken, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, used_at, ip_address, created_at
		FROM password_reset_tokens WHERE token_hash = $1`
	var t models.PasswordResetToken
	err := r.pool.QueryRow(ctx, query, hash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.UsedAt, &t.IPAddress, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *PasswordResetRepository) MarkUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE password_reset_tokens SET used_at = NOW() WHERE id = $1`, id)
	return err
}

// InvalidateByUserID set used_at untuk semua token milik user.
// Dipakai saat user request reset baru, atau setelah reset success.
func (r *PasswordResetRepository) InvalidateByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE password_reset_tokens SET used_at = NOW() WHERE user_id = $1 AND used_at IS NULL`,
		userID)
	return err
}

// =============================================================================
// Refresh Tokens
// =============================================================================

type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, t *models.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, device_info, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		t.UserID, t.TokenHash, t.DeviceInfo, t.IPAddress, t.ExpiresAt,
	).Scan(&t.ID, &t.CreatedAt)
}

func (r *RefreshTokenRepository) GetByTokenHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	query := `
		SELECT id, user_id, token_hash, device_info, ip_address, expires_at, revoked_at, created_at
		FROM refresh_tokens WHERE token_hash = $1`
	var t models.RefreshToken
	err := r.pool.QueryRow(ctx, query, hash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.DeviceInfo, &t.IPAddress,
		&t.ExpiresAt, &t.RevokedAt, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

// Revoke set revoked_at = now untuk satu token.
func (r *RefreshTokenRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

// RevokeAllByUserID revoke semua refresh token user (dipakai saat ganti password).
func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}

// DeleteExpired hapus token expired/revoked yang sudah lama (cron cleanup).
func (r *RefreshTokenRepository) DeleteExpired(ctx context.Context) (int64, error) {
	cmd, err := r.pool.Exec(ctx, `
		DELETE FROM refresh_tokens
		WHERE expires_at < NOW() OR (revoked_at IS NOT NULL AND revoked_at < NOW() - INTERVAL '7 days')`)
	if err != nil {
		return 0, err
	}
	return cmd.RowsAffected(), nil
}

// To suppress unused import warning when time is only used implicitly
var _ = time.Now
