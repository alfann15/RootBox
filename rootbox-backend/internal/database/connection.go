package database

import (
	"context"
	"fmt"
	"time"

	"github.com/alfanzaid/rootbox-backend/internal/config"
	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// DB membungkus pgxpool.Pool sebagai entry point database aplikasi.
type DB struct {
	Pool *pgxpool.Pool
}

// Connect membuat koneksi pool ke PostgreSQL berdasarkan config.
// Akan return error jika tidak bisa konek atau ping gagal.
func Connect(ctx context.Context, cfg config.DBConfig) (*DB, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}

	poolCfg.MaxConns = int32(cfg.MaxOpenConns)
	poolCfg.MinConns = int32(cfg.MaxIdleConns)
	poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	poolCfg.MaxConnIdleTime = 30 * time.Second
	poolCfg.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	utils.Logger().Info("database connected",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.Name),
		zap.Int32("max_conns", poolCfg.MaxConns),
	)

	return &DB{Pool: pool}, nil
}

// Close menutup koneksi pool.
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
		utils.Logger().Info("database connection closed")
	}
}

// Ping cek apakah database masih bisa diakses (untuk health check).
func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}
