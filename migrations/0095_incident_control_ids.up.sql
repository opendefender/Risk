-- #1933 — an incident names the internal controls it shows failed or bypassed.
--
-- Additive, like risk_ids and asset_ids in 0051: a jsonb list of ids of the
-- controls table, checked against the tenant by the service before any write.
-- incidents is also created by the AutoMigrate layer, hence IF EXISTS: on a
-- database where this file runs first, AutoMigrate adds the same column.

ALTER TABLE IF EXISTS incidents
    ADD COLUMN IF NOT EXISTS control_ids JSONB DEFAULT '[]'::jsonb;
