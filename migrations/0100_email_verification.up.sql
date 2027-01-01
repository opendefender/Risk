-- #1869 — a self-registered account confirms its email address.
--
-- users.email_unconfirmed_since is set when somebody signs up on their own, and
-- cleared when the address is proved (link, password reset, confirmed change).
-- NULL means "nothing to confirm": every account that exists before this
-- migration, and every account made by an invitation, an identity provider or
-- the first-administrator setup. No backfill is needed, so nobody is locked out
-- by the upgrade, whether the schema comes from this file or from AutoMigrate.
--
-- email_verification_tokens holds one row per link sent: the SHA-256 of the
-- secret (never the secret), the address it was sent to, valid 24 hours, spent
-- once. users has no tenant scope of its own (an account's email is global), so
-- this table has no tenant_id either: every query filters on the user's id or on
-- the token hash.
--
-- Expand only. Idempotent: AutoMigrate creates the same objects on boot.

ALTER TABLE users ADD COLUMN IF NOT EXISTS email_unconfirmed_since timestamptz;

-- When a session was last opened or renewed on an account that has not confirmed.
-- The sweep that erases abandoned accounts needs a trace that signing out keeps.
ALTER TABLE users ADD COLUMN IF NOT EXISTS unconfirmed_seen_at timestamptz;

CREATE TABLE IF NOT EXISTS email_verification_tokens (
    id         uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid         NOT NULL,
    email      varchar(320) NOT NULL,
    token_hash varchar(64)  NOT NULL,
    expires_at timestamptz  NOT NULL,
    used_at    timestamptz,
    created_at timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_email_verification_tokens_token_hash
    ON email_verification_tokens (token_hash);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_user_created
    ON email_verification_tokens (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_email_verification_tokens_expires_at
    ON email_verification_tokens (expires_at);
