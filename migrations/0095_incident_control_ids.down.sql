-- #1933 — reverts 0095. Risk and asset links stay; only control links go.

ALTER TABLE IF EXISTS incidents DROP COLUMN IF EXISTS control_ids;
