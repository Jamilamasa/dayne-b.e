DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'dayne_loans'
          AND column_name = 'uncle_name'
    ) THEN
        IF NOT EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = current_schema()
              AND table_name = 'dayne_loans'
              AND column_name = 'lender_name'
        ) THEN
            EXECUTE 'ALTER TABLE dayne_loans RENAME COLUMN uncle_name TO lender_name';
        END IF;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'dayne_loans'
          AND column_name = 'uncle_email'
    ) THEN
        IF NOT EXISTS (
            SELECT 1
            FROM information_schema.columns
            WHERE table_schema = current_schema()
              AND table_name = 'dayne_loans'
              AND column_name = 'lender_email'
        ) THEN
            EXECUTE 'ALTER TABLE dayne_loans RENAME COLUMN uncle_email TO lender_email';
        END IF;
    END IF;
END $$;

UPDATE dayne_audit_events
SET actor_type = 'lender'
WHERE actor_type = 'uncle';

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.tables
        WHERE table_schema = current_schema()
          AND table_name = 'dayne_audit_events'
    ) THEN
        EXECUTE 'ALTER TABLE dayne_audit_events DROP CONSTRAINT IF EXISTS dayne_audit_events_actor_type_check';
        EXECUTE 'ALTER TABLE dayne_audit_events
                 ADD CONSTRAINT dayne_audit_events_actor_type_check
                 CHECK (actor_type IN (''borrower'', ''lender'', ''system''))';
    END IF;
END $$;
