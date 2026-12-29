-- #1916 — a user changes the email address of their own account.
--
-- One row per request. The link sent to the NEW address carries a secret whose
-- SHA-256 is stored here (never the secret), valid one hour, spent once. A new
-- request by the same user spends their earlier unconfirmed rows, and the rows
-- of the last hour are the per-user cap of five requests.
--
-- users has no tenant_id (an account's email is global), so this table has
-- none either: it is keyed by user_id, and every query filters on the
-- signed-in user's id or on the token hash.
--
-- Expand only: a new table and its indexes, nothing else touched. Idempotent:
-- AutoMigrate creates the same table on boot.

CREATE TABLE IF NOT EXISTS email_change_tokens (
    id                 uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            uuid         NOT NULL,
    new_email          varchar(320) NOT NULL,
    token_hash         varchar(64)  NOT NULL,
    expires_at         timestamptz  NOT NULL,
    used_at            timestamptz,
    request_ip         varchar(64),
    request_user_agent varchar(512),
    created_at         timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_email_change_tokens_token_hash
    ON email_change_tokens (token_hash);
CREATE INDEX IF NOT EXISTS idx_email_change_tokens_user_created
    ON email_change_tokens (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_email_change_tokens_expires_at
    ON email_change_tokens (expires_at);
