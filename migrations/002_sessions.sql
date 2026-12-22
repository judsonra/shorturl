-- +goose Up
CREATE TABLE sessions (
 token_hash bytea PRIMARY KEY,
 subject text NOT NULL,
 email text NOT NULL,
 name text NOT NULL,
 expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_expiration ON sessions(expires_at);
