CREATE TABLE IF NOT EXISTS dayne_loans (
    id UUID PRIMARY KEY,
    public_token UUID NOT NULL UNIQUE,
    manage_token UUID NOT NULL UNIQUE,
    borrower_name TEXT NOT NULL,
    borrower_email TEXT NOT NULL,
    lender_name TEXT NOT NULL,
    lender_email TEXT NOT NULL,
    total_amount_cents BIGINT NOT NULL CHECK (total_amount_cents > 0),
    monthly_amount_cents BIGINT NOT NULL CHECK (monthly_amount_cents > 0),
    currency CHAR(3) NOT NULL DEFAULT 'USD',
    start_date DATE NOT NULL,
    reminder_day_of_month SMALLINT NOT NULL CHECK (reminder_day_of_month BETWEEN 1 AND 28),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS dayne_payments (
    id UUID PRIMARY KEY,
    loan_id UUID NOT NULL REFERENCES dayne_loans(id) ON DELETE CASCADE,
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    paid_at DATE NOT NULL,
    proof_object_key TEXT,
    proof_filename TEXT,
    note TEXT,
    status TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')) DEFAULT 'pending',
    rejection_reason TEXT,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS dayne_idx_payments_loan_id ON dayne_payments(loan_id);
CREATE INDEX IF NOT EXISTS dayne_idx_payments_status ON dayne_payments(status);
CREATE INDEX IF NOT EXISTS dayne_idx_loans_reminder_day ON dayne_loans(reminder_day_of_month);
