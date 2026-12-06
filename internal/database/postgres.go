package database

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil { return nil, err }
	cfg.MaxConns = 12
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil { return nil, err }
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil { pool.Close(); return nil, err }
	statements := []string{
		"CREATE TABLE IF NOT EXISTS biometric_consents (user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, purpose VARCHAR(80) NOT NULL, consent_version VARCHAR(40) NOT NULL, granted_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ NULL, updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE TABLE IF NOT EXISTS biometric_consent_events (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, action VARCHAR(20) NOT NULL CHECK (action IN ('granted','revoked')), purpose VARCHAR(80) NOT NULL, consent_version VARCHAR(40) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE INDEX IF NOT EXISTS idx_biometric_consent_events_user_created ON biometric_consent_events(user_id, created_at DESC)",
	}
	for _, statement := range statements {
		if _, err := pool.Exec(pingCtx, statement); err != nil { pool.Close(); return nil, err }
	}
	return pool, nil
}
