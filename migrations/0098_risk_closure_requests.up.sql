-- #1965 — an untreated risk closes only with a reason and the agreement of its
-- owner and of the CISO. One row per request; at most one pending per risk.
--
-- mitigations.cancel_reason: cancelling a mitigation now needs a reason. Rows
-- cancelled before keep an empty one, and their risk asks for it before it can
-- be marked treated.
--
-- Expand only and idempotent: AutoMigrate creates the same objects on boot.

CREATE TABLE IF NOT EXISTS risk_closure_requests (
    id                 uuid         PRIMARY KEY,
    tenant_id          uuid         NOT NULL,
    risk_id            uuid         NOT NULL,
    status             varchar(16)  NOT NULL DEFAULT 'pending',
    reason             text         NOT NULL,
    from_state         varchar(24)  NOT NULL,
    owner_id           uuid         NOT NULL,
    requested_by       uuid         NOT NULL,
    requested_at       timestamptz  NOT NULL,
    second_approver_id uuid,
    decided_by         uuid,
    decided_at         timestamptz,
    decision_comment   text,
    score_at_closure   numeric
);

CREATE INDEX IF NOT EXISTS idx_risk_closure_tenant_risk
    ON risk_closure_requests (tenant_id, risk_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_risk_closure_pending
    ON risk_closure_requests (tenant_id, risk_id) WHERE status = 'pending';

ALTER TABLE IF EXISTS mitigations
    ADD COLUMN IF NOT EXISTS cancel_reason text;
