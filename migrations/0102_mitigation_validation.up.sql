-- #2001 — a mitigation is finished only once somebody other than its author
-- validates it. Records who submitted it and when, and everybody who ever
-- created, owned, carried out or submitted it: nobody leaves that list.
--
-- No backfill, on purpose: a mitigation finished before the rule has no
-- submission date, which is how it is told apart and asked for a validation.
--
-- Expand only and idempotent: AutoMigrate adds the same columns on boot.

ALTER TABLE IF EXISTS mitigations
    ADD COLUMN IF NOT EXISTS submitted_by uuid,
    ADD COLUMN IF NOT EXISTS submitted_at timestamptz,
    ADD COLUMN IF NOT EXISTS contributors jsonb DEFAULT '[]'::jsonb;
