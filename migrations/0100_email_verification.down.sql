-- #1869 — reverts 0100. Links already sent stop working, and accounts still
-- waiting for a confirmation become ordinary accounts.

DROP TABLE IF EXISTS email_verification_tokens;
ALTER TABLE users DROP COLUMN IF EXISTS unconfirmed_seen_at;
ALTER TABLE users DROP COLUMN IF EXISTS email_unconfirmed_since;
