package services

import (
	"context"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/repositories"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AnalyticsService menyediakan dashboard analytics untuk admin.
type AnalyticsService struct {
	pool  *pgxpool.Pool
	users *repositories.UserRepository
}

func NewAnalyticsService(pool *pgxpool.Pool, users *repositories.UserRepository) *AnalyticsService {
	return &AnalyticsService{pool: pool, users: users}
}

// Analytics holds dashboard data.
type Analytics struct {
	Users    UserAnalytics    `json:"users"`
	Storage  StorageAnalytics `json:"storage"`
	Activity ActivityAnalytics `json:"activity"`
}

type UserAnalytics struct {
	Total        int `json:"total"`
	Active       int `json:"active"`
	Unverified   int `json:"unverified"`
	Suspended    int `json:"suspended"`
	NewThisMonth int `json:"new_this_month"`
}

type StorageAnalytics struct {
	TotalUsed     int64 `json:"total_used"`
	TotalQuota    int64 `json:"total_quota"`
	FilesCount    int   `json:"files_count"`
	FoldersCount  int   `json:"folders_count"`
}

type ActivityAnalytics struct {
	LoginsToday    int `json:"logins_today"`
	UploadsToday   int `json:"uploads_today"`
	DownloadsToday int `json:"downloads_today"`
}

// Get return semua analytics data.
func (s *AnalyticsService) Get(ctx context.Context) (*Analytics, error) {
	a := &Analytics{}

	// User stats
	statusCounts, err := s.users.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	a.Users.Total = statusCounts["active"] + statusCounts["unverified"] + statusCounts["suspended"]
	a.Users.Active = statusCounts["active"]
	a.Users.Unverified = statusCounts["unverified"]
	a.Users.Suspended = statusCounts["suspended"]

	monthAgo := time.Now().AddDate(0, -1, 0)
	a.Users.NewThisMonth, _ = s.users.CountNewSince(ctx, monthAgo)

	// Storage stats
	if err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(storage_used), 0), COALESCE(SUM(storage_quota), 0) FROM users`,
	).Scan(&a.Storage.TotalUsed, &a.Storage.TotalQuota); err != nil {
		return nil, err
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM files WHERE deleted_at IS NULL`,
	).Scan(&a.Storage.FilesCount); err != nil {
		return nil, err
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM folders WHERE deleted_at IS NULL`,
	).Scan(&a.Storage.FoldersCount); err != nil {
		return nil, err
	}

	// Activity stats (today)
	today := time.Now().Truncate(24 * time.Hour)
	_ = s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_logs WHERE action = 'user.login' AND created_at >= $1`,
		today,
	).Scan(&a.Activity.LoginsToday)

	_ = s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_logs WHERE action = 'file.upload' AND created_at >= $1`,
		today,
	).Scan(&a.Activity.UploadsToday)

	_ = s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_logs WHERE action = 'file.download' AND created_at >= $1`,
		today,
	).Scan(&a.Activity.DownloadsToday)

	return a, nil
}

// GetActivityLog list activity log semua user dengan filter (admin).
type ActivityLogParams struct {
	UserID  *string
	Action  string
	Limit   int
	Offset  int
}

func (s *AnalyticsService) GetActivityLog(ctx context.Context, p ActivityLogParams) ([]ActivityLogEntry, int, error) {
	conditions := []string{"1=1"}
	args := []any{}
	idx := 1

	if p.UserID != nil && *p.UserID != "" {
		conditions = append(conditions, "al.user_id = $"+itoaShortAdmin(idx))
		args = append(args, *p.UserID)
		idx++
	}
	if p.Action != "" {
		conditions = append(conditions, "al.action = $"+itoaShortAdmin(idx))
		args = append(args, p.Action)
		idx++
	}

	whereClause := join(conditions, " AND ")

	var total int
	if err := s.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM activity_logs al WHERE "+whereClause, args...,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `
		SELECT al.id, al.user_id, u.username, al.action, al.resource_type, al.resource_id,
			al.ip_address, al.user_agent, al.metadata, al.created_at
		FROM activity_logs al
		LEFT JOIN users u ON u.id = al.user_id
		WHERE ` + whereClause + `
		ORDER BY al.created_at DESC LIMIT $` + itoaShortAdmin(idx) + ` OFFSET $` + itoaShortAdmin(idx+1)
	args = append(args, p.Limit, p.Offset)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []ActivityLogEntry
	for rows.Next() {
		var e ActivityLogEntry
		var metaRaw []byte
		if err := rows.Scan(&e.ID, &e.UserID, &e.Username, &e.Action, &e.ResourceType,
			&e.ResourceID, &e.IPAddress, &e.UserAgent, &metaRaw, &e.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		if len(metaRaw) > 0 {
			_ = unmarshalJSON(metaRaw, &e.Metadata)
		}
		logs = append(logs, e)
	}
	return logs, total, rows.Err()
}

// ActivityLogEntry untuk admin viewer.
type ActivityLogEntry struct {
	ID           string
	UserID       *string
	Username     *string
	Action       string
	ResourceType *string
	ResourceID   *string
	IPAddress    *string
	UserAgent    *string
	Metadata     map[string]any
	CreatedAt    time.Time
}

func itoaShortAdmin(i int) string {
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

func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += sep + parts[i]
	}
	return out
}
