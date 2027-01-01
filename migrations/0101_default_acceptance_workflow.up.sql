-- #1985: every organization has a workflow for accepting a risk: the owner of
-- the risk, then the CISO.
--
-- Written once per organization. One that ever had a workflow for risk
-- acceptance, kept, disabled or deleted, is left alone: deleting it was a choice.
-- Mirrored in PrepareForAutoMigrate for installs that never run this layer.
-- Both tables are created by AutoMigrate, hence IF EXISTS and the guard.

ALTER TABLE IF EXISTS approval_workflows
    ADD COLUMN IF NOT EXISTS is_default BOOLEAN NOT NULL DEFAULT false;

DO $$
BEGIN
    IF to_regclass('approval_workflows') IS NULL OR to_regclass('organizations') IS NULL THEN
        RETURN;
    END IF;
    INSERT INTO approval_workflows
        (id, tenant_id, name, description, entity_type, action, request_type, mode,
         expires_in_hours, enabled, is_default, steps, created_by, created_at, updated_at)
    SELECT gen_random_uuid(), o.id, 'Acceptation d''un risque', 'Le responsable du risque, puis le RSSI.',
           'risk_acceptance', 'accept', 'risk_acceptance', 'sequential', 0, true, true,
           '[{"order":0,"name":"Responsable du risque","approver_role":"this_risk_owner","min_approvals":1},{"order":1,"name":"RSSI","approver_role":"rssi","min_approvals":1}]'::jsonb,
           '00000000-0000-0000-0000-000000000000', now(), now()
      FROM organizations o
     WHERE NOT EXISTS (SELECT 1 FROM approval_workflows w
                        WHERE w.tenant_id = o.id
                          AND (w.is_default OR w.entity_type = 'risk_acceptance'));
END $$;
