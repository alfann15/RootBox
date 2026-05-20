package repositories

import (
	"context"
	"encoding/json"

	"github.com/alfanzaid/rootbox-backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ActivityRepository struct {
	pool *pgxpool.Pool
}

func NewActivityRepository(pool *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{pool: pool}
}

// Create insert activity log record.
func (r *ActivityRepository) Create(ctx context.Context, log *models.ActivityLog) error {
	var metadataJSON []byte
	if log.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(log.Metadata)
		if err != nil {
			return err
		}
	} else {
		metadataJSON = []byte("{}")
	}

	query := `
		INSERT INTO activity_logs (user_id, action, resource_type, resource_id, ip_address, user_agent, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query,
		log.UserID, log.Action, log.ResourceType, log.ResourceID,
		log.IPAddress, log.UserAgent, metadataJSON,
	).Scan(&log.ID, &log.CreatedAt)
}

// ListByUserID list activity log milik 1 user dengan pagination.
func (r *ActivityRepository) ListByUserID(ctx context.Context, userID, action string, limit, offset int) ([]models.ActivityLog, int, error) {
	// Count total
	var total int
	countQuery := `SELECT COUNT(*) FROM activity_logs WHERE user_id = $1`
	args := []any{userID}
	if action != "" {
		countQuery += ` AND action = $2`
		args = append(args, action)
	}
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// List
	listQuery := `
		SELECT id, user_id, action, resource_type, resource_id, ip_address, user_agent, metadata, created_at
		FROM activity_logs WHERE user_id = $1`
	if action != "" {
		listQuery += ` AND action = $2`
		listQuery += ` ORDER BY created_at DESC LIMIT $3 OFFSET $4`
		args = append(args, limit, offset)
	} else {
		listQuery += ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`
		args = append(args, limit, offset)
	}

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var l models.ActivityLog
		var metadataRaw []byte
		if err := rows.Scan(
			&l.ID, &l.UserID, &l.Action, &l.ResourceType, &l.ResourceID,
			&l.IPAddress, &l.UserAgent, &metadataRaw, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if len(metadataRaw) > 0 {
			_ = json.Unmarshal(metadataRaw, &l.Metadata)
		}
		logs = append(logs, l)
	}
	return logs, total, rows.Err()
}
