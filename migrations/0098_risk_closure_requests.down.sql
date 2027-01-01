-- #1965 — reverts 0098. The reasons and agreements recorded meanwhile stay in
-- the audit trail.

ALTER TABLE IF EXISTS mitigations DROP COLUMN IF EXISTS cancel_reason;
DROP TABLE IF EXISTS risk_closure_requests;
