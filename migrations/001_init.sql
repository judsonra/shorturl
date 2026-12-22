-- +goose Up
CREATE TABLE urls (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 code varchar(8) UNIQUE NOT NULL,
 original_url text NOT NULL,
 management_token_hash bytea NOT NULL,
 click_count bigint NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL,
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 last_accessed_at timestamptz,
 CHECK(expires_at>created_at AND expires_at<=created_at+interval '2 years')
);
CREATE INDEX urls_expiration ON urls(expires_at);
CREATE TABLE rate_limits (id bytea PRIMARY KEY, bucket timestamptz NOT NULL, hits integer NOT NULL);
CREATE INDEX rate_bucket ON rate_limits(bucket);
