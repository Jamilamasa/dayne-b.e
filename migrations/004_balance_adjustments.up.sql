CREATE TABLE IF NOT EXISTS dayne_balance_adjustments (
    id UUID PRIMARY KEY,
    loan_id UUID NOT NULL REFERENCES dayne_loans(id) ON DELETE CASCADE,
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    note TEXT,
    actor_type TEXT NOT NULL DEFAULT 'lender' CHECK (actor_type IN ('lender', 'system')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS dayne_idx_balance_adjustments_loan_id ON dayne_balance_adjustments(loan_id, created_at DESC);
