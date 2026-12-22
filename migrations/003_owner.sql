-- +goose Up
ALTER TABLE urls ADD COLUMN owner_subject text;
CREATE INDEX urls_owner ON urls(owner_subject);
CREATE TABLE blocked_accounts (
 subject text PRIMARY KEY,
 blocked_at timestamptz NOT NULL DEFAULT now()
);
