-- #1964 — reverts 0097. The timeline keeps the history of the requests.

ALTER TABLE IF EXISTS incidents
    DROP COLUMN IF EXISTS downgrade_requested_at,
    DROP COLUMN IF EXISTS downgrade_requested_by,
    DROP COLUMN IF EXISTS downgrade_reason,
    DROP COLUMN IF EXISTS downgrade_to,
    DROP COLUMN IF EXISTS peak_severity;
