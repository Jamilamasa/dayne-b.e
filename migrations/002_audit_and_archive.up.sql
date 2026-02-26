CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE dayne_loans
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed')),
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS archived_token UUID;

UPDATE dayne_loans
SET archived_token = gen_random_uuid()
WHERE archived_token IS NULL;

ALTER TABLE dayne_loans
    ALTER COLUMN archived_token SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS dayne_idx_loans_archived_token ON dayne_loans(archived_token);
CREATE INDEX IF NOT EXISTS dayne_idx_loans_status ON dayne_loans(status);

CREATE TABLE IF NOT EXISTS dayne_audit_events (
    id UUID PRIMARY KEY,
    loan_id UUID NOT NULL REFERENCES dayne_loans(id) ON DELETE CASCADE,
    actor_type TEXT NOT NULL CHECK (actor_type IN ('borrower', 'lender', 'system')),
    actor_display TEXT NOT NULL,
    action TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS dayne_idx_audit_events_loan_id_created_at ON dayne_audit_events(loan_id, created_at DESC);

CREATE OR REPLACE FUNCTION dayne_prevent_audit_event_mutation()
RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'dayne_audit_events are immutable';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS dayne_trg_prevent_audit_event_update ON dayne_audit_events;
DROP TRIGGER IF EXISTS dayne_trg_prevent_audit_event_delete ON dayne_audit_events;

CREATE TRIGGER dayne_trg_prevent_audit_event_update
BEFORE UPDATE ON dayne_audit_events
FOR EACH ROW EXECUTE FUNCTION dayne_prevent_audit_event_mutation();

CREATE TRIGGER dayne_trg_prevent_audit_event_delete
BEFORE DELETE ON dayne_audit_events
FOR EACH ROW EXECUTE FUNCTION dayne_prevent_audit_event_mutation();
