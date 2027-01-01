-- #2001 — reverts 0102. Who submitted each mitigation stays in the audit trail.

ALTER TABLE IF EXISTS mitigations
    DROP COLUMN IF EXISTS submitted_by,
    DROP COLUMN IF EXISTS submitted_at,
    DROP COLUMN IF EXISTS contributors;
