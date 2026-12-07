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
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil { pool.Close(); return nil, err }
	statements := []string{
		"CREATE TABLE IF NOT EXISTS users (id BIGSERIAL PRIMARY KEY, name VARCHAR(80) NOT NULL, email VARCHAR(254) NOT NULL UNIQUE, entries INTEGER NOT NULL DEFAULT 0 CHECK (entries >= 0), joined TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE TABLE IF NOT EXISTS login (email VARCHAR(254) PRIMARY KEY REFERENCES users(email) ON DELETE CASCADE, password_hash TEXT NOT NULL)",
		"CREATE TABLE IF NOT EXISTS recognition_events (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, provider VARCHAR(80) NOT NULL, status VARCHAR(30) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS face_count INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS image_width INTEGER NOT NULL DEFAULT 0",
		"ALTER TABLE recognition_events ADD COLUMN IF NOT EXISTS image_height INTEGER NOT NULL DEFAULT 0",
		"CREATE INDEX IF NOT EXISTS idx_recognition_events_user_created ON recognition_events(user_id, created_at DESC)",
		"CREATE TABLE IF NOT EXISTS vision_events (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, capability VARCHAR(40) NOT NULL, result_count INTEGER NOT NULL DEFAULT 0, image_width INTEGER NOT NULL DEFAULT 0, image_height INTEGER NOT NULL DEFAULT 0, processing_ms BIGINT NOT NULL DEFAULT 0, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE INDEX IF NOT EXISTS idx_vision_events_user_created ON vision_events(user_id, created_at DESC)",
		"CREATE TABLE IF NOT EXISTS biometric_consents (user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, purpose VARCHAR(80) NOT NULL, consent_version VARCHAR(40) NOT NULL, granted_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ NULL, updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE TABLE IF NOT EXISTS biometric_consent_events (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, action VARCHAR(20) NOT NULL CHECK (action IN ('granted','revoked')), purpose VARCHAR(80) NOT NULL, consent_version VARCHAR(40) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE INDEX IF NOT EXISTS idx_biometric_consent_events_user_created ON biometric_consent_events(user_id, created_at DESC)",
		"CREATE TABLE IF NOT EXISTS security_events (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, event_type VARCHAR(80) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW())",
		"CREATE INDEX IF NOT EXISTS idx_security_events_user_created ON security_events(user_id, created_at DESC)",
		"ALTER TABLE users ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active'",
		"CREATE INDEX IF NOT EXISTS idx_users_status_joined ON users(status, joined DESC)",
		"CREATE TABLE IF NOT EXISTS user_sessions (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE, token_hash CHAR(64) NOT NULL UNIQUE, user_agent TEXT NOT NULL DEFAULT '', ip_address VARCHAR(64) NOT NULL DEFAULT '', created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ NULL)",
		"CREATE INDEX IF NOT EXISTS idx_user_sessions_user_active ON user_sessions(user_id, revoked_at, expires_at)",
	}
	for _, statement := range statements {
		if _, err := pool.Exec(pingCtx, statement); err != nil { pool.Close(); return nil, err }
	}
	return pool, nil
}
