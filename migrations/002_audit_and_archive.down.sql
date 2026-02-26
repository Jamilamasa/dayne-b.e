DROP TRIGGER IF EXISTS dayne_trg_prevent_audit_event_delete ON dayne_audit_events;
DROP TRIGGER IF EXISTS dayne_trg_prevent_audit_event_update ON dayne_audit_events;
DROP FUNCTION IF EXISTS dayne_prevent_audit_event_mutation();

DROP TABLE IF EXISTS dayne_audit_events;

DROP INDEX IF EXISTS dayne_idx_loans_status;
DROP INDEX IF EXISTS dayne_idx_loans_archived_token;

ALTER TABLE dayne_loans
    DROP COLUMN IF EXISTS archived_token,
    DROP COLUMN IF EXISTS completed_at,
    DROP COLUMN IF EXISTS status;
