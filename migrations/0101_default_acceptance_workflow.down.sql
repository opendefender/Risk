-- #1985: the workflows stay, requests refer to them. Only the marker goes.
ALTER TABLE IF EXISTS approval_workflows DROP COLUMN IF EXISTS is_default;
