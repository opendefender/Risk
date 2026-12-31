-- #1880 — amounts rest on figures the organisation entered, nothing else (ADR 0019).
--
-- Expand only, idempotent. risks, board_reports and tenant_score_snapshots are
-- also created by the AutoMigrate layer, hence IF EXISTS: on a database where
-- this file runs first, AutoMigrate adds the same columns.

-- The SmartScore no longer counts an amount nobody entered, so stored scores
-- move. Each score says which version of the model gave it, and keeps the one
-- it replaced so the screen can show both.
ALTER TABLE IF EXISTS risks
    ADD COLUMN IF NOT EXISTS smart_formula_version VARCHAR(20) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS smart_previous_score NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS smart_previous_level VARCHAR(20) NOT NULL DEFAULT '';

-- The exposure a board report was generated with: amount, currency, risks
-- quantified, rate, its date and source. NULL on earlier reports, whose total
-- came from a fixed value per criticality.
ALTER TABLE IF EXISTS board_reports
    ADD COLUMN IF NOT EXISTS exposure_snapshot JSONB;

-- 'entered' when the day's exposure adds entered amounts only. Empty on earlier
-- rows, which are not comparable and are left out of the quarterly change.
ALTER TABLE IF EXISTS tenant_score_snapshots
    ADD COLUMN IF NOT EXISTS ale_basis VARCHAR(16) NOT NULL DEFAULT '';
