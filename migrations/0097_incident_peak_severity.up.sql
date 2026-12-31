-- #1964 — the highest severity an incident reached, and the downgrade waiting
-- for a second person.
--
-- The post-mortem obligation reads peak_severity, so lowering the severity no
-- longer lifts it. Existing incidents take the highest of their current severity
-- and their recorded changes ("Severity changed from X to Y").
-- Additive. Mirrored in PrepareForAutoMigrate for installs that never run this
-- layer; incidents is created by AutoMigrate, hence IF EXISTS.

ALTER TABLE IF EXISTS incidents
    ADD COLUMN IF NOT EXISTS peak_severity VARCHAR(16),
    ADD COLUMN IF NOT EXISTS downgrade_to VARCHAR(16),
    ADD COLUMN IF NOT EXISTS downgrade_reason TEXT,
    ADD COLUMN IF NOT EXISTS downgrade_requested_by VARCHAR(64),
    ADD COLUMN IF NOT EXISTS downgrade_requested_at TIMESTAMPTZ;

DO $$
BEGIN
    IF to_regclass('incidents') IS NULL THEN
        RETURN;
    END IF;
    IF to_regclass('incident_timelines') IS NOT NULL THEN
        UPDATE incidents i
           SET peak_severity = (ARRAY['low','medium','high','critical'])[GREATEST(
                 array_position(ARRAY['low','medium','high','critical'], lower(i.severity)), h.reached)]
          FROM (SELECT incident_id, MAX(GREATEST(
                         array_position(ARRAY['low','medium','high','critical'], lower(split_part(message, ' ', 4))),
                         array_position(ARRAY['low','medium','high','critical'], lower(split_part(message, ' ', 6))))) AS reached
                  FROM incident_timelines
                 WHERE event_type = 'severity_change'
                 GROUP BY incident_id) h
         WHERE h.incident_id = i.id AND h.reached IS NOT NULL
           AND COALESCE(i.peak_severity, '') = '';
    END IF;
    UPDATE incidents SET peak_severity = severity WHERE COALESCE(peak_severity, '') = '';
END $$;
