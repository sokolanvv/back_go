package db

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	createExtension string = "CREATE EXTENSION IF NOT EXISTS timescaledb"
	createOrgTable  string = `CREATE TABLE IF NOT EXISTS organizations (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	type TEXT NOT NULL CHECK (type IN ('owner', 'client')),
	phone TEXT,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

	createUsersTable string = `CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	login TEXT UNIQUE NOT NULL,
	password TEXT NOT NULL,
	full_name TEXT NOT NULL,
	phone TEXT,
	role TEXT NOT NULL CHECK (role IN ('admin', 'client')),
	organization_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
	is_active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

	createSessionsTable string = `CREATE TABLE IF NOT EXISTS sessions (
	token TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TIMESTAMPTZ NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

	createSessionIndex string = `CREATE INDEX F NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);`

	createSitesTable string = `CREATE TABLE IF NOT EXISTS sites (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	address TEXT NOT NULL,
	client_id TEXT NOT NULL REFERENCES organizations(id) ON DELETE RESTRICT,
);`
)

type Store struct {
	Pool *pgxpool.Pool
}

func NewStore(ctx context.Context) (*Store, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.Join(
			errors.New("Parse DATABASE_URL error:"),
			err,
		)
	}

	cfg.MaxConns = 15
	cfg.MinConns = 2
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 10 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, errors.Join(
			errors.New("Failed to create pool:"),
			err,
		)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.Join(
			errors.New("Failed to ping DB:"),
			err,
		)
	}

	s := &Store{Pool: pool}
	if err := s.migrate(ctx); err != nil {
		s.Close()
		return nil, errors.Join(
			errors.New("Couldn't migrate schema:"),
			err,
		)
	}

	return s, nil
}

func (s *Store) Close() {
	s.Pool.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		login TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at TIMESTAMPTZ NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
	`

	_, err := s.Pool.Exec(ctx, schema)
	return err
}
