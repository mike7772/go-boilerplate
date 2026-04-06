package migrations

import "gorm.io/gorm"

// Migration: 20260406185522_initial_schema
// Created:   2026-04-06T18:55:22+03:00

type InitialSchema struct{}

func (m *InitialSchema) Name() string { return "20260406185522_initial_schema" }

func (m *InitialSchema) Up(db *gorm.DB) error {
	return db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id uuid PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		password TEXT NOT NULL,
		created_at TIMESTAMPTZ,
		updated_at TIMESTAMPTZ,
		deleted_at TIMESTAMPTZ
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
	CREATE TABLE IF NOT EXISTS user_auths (
		id uuid PRIMARY KEY,
		user_id uuid NOT NULL,
		provider varchar(20) NOT NULL,
		provider_id varchar(255),
		password_hash varchar(255),
		created_at TIMESTAMPTZ,
		updated_at TIMESTAMPTZ
	);
	CREATE INDEX IF NOT EXISTS idx_user_auths_user_id ON user_auths(user_id);
	CREATE INDEX IF NOT EXISTS idx_user_auths_provider ON user_auths(provider);
	CREATE INDEX IF NOT EXISTS idx_user_auths_provider_id ON user_auths(provider_id);
	CREATE TABLE IF NOT EXISTS sessions (
		id uuid PRIMARY KEY,
		user_id uuid NOT NULL,
		token_hash varchar(255) NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		ip varchar(45),
		user_agent varchar(512),
		created_at TIMESTAMPTZ
	);
	CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions(token_hash);
	CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);
	CREATE TABLE IF NOT EXISTS password_resets (
		id uuid PRIMARY KEY,
		user_id uuid NOT NULL,
		token_hash varchar(255) NOT NULL,
		expires_at TIMESTAMPTZ NOT NULL,
		created_at TIMESTAMPTZ
	);
	CREATE INDEX IF NOT EXISTS idx_password_resets_user_id ON password_resets(user_id);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_password_resets_token_hash ON password_resets(token_hash);
	CREATE INDEX IF NOT EXISTS idx_password_resets_expires_at ON password_resets(expires_at);
`).Error
}

func (m *InitialSchema) Down(db *gorm.DB) error {
	return db.Exec(`
	DROP TABLE IF EXISTS users;
	DROP TABLE IF EXISTS user_auths;
	DROP TABLE IF EXISTS sessions;
	DROP TABLE IF EXISTS password_resets;
`).Error
}

func init() {
	Register(&InitialSchema{})
}
