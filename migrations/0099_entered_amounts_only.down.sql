-- #1880 — reverts 0099. Loses the previous SmartScore kept beside each score,
-- the exposure frozen in the board reports generated since, and the mark on
-- comparable exposure snapshots. No amount entered by an organisation is touched.

ALTER TABLE IF EXISTS tenant_score_snapshots
    DROP COLUMN IF EXISTS ale_basis;

ALTER TABLE IF EXISTS board_reports
    DROP COLUMN IF EXISTS exposure_snapshot;

ALTER TABLE IF EXISTS risks
    DROP COLUMN IF EXISTS smart_previous_level,
    DROP COLUMN IF EXISTS smart_previous_score,
    DROP COLUMN IF EXISTS smart_formula_version;
