-- #1876 — the board report names its approver.
--
-- The approver's display name is frozen on the report when it is approved,
-- as organization_name is frozen at generation: the PDF given to a board
-- keeps naming who endorsed it even after that account leaves the
-- organization. Additive; reports approved earlier keep an empty value and
-- the renderer resolves approved_by for them, as it did before.
--
-- board_reports is still created by the AutoMigrate layer (ADR 0017 moves it
-- to SQL in #1670), hence IF EXISTS: on a database where this file runs
-- first, AutoMigrate adds the same column from the model.

ALTER TABLE IF EXISTS board_reports
    ADD COLUMN IF NOT EXISTS approved_by_name varchar(255) NOT NULL DEFAULT '';
