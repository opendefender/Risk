-- #1876 — reverts 0094. The approver id and date stay on the report; only the
-- frozen display name goes.

ALTER TABLE IF EXISTS board_reports DROP COLUMN IF EXISTS approved_by_name;
