package models

import "time"

type Loan struct {
	ID                 string     `db:"id" json:"id"`
	PublicToken        string     `db:"public_token" json:"public_token"`
	ManageToken        string     `db:"manage_token" json:"manage_token"`
	ArchivedToken      string     `db:"archived_token" json:"archived_token"`
	BorrowerName       string     `db:"borrower_name" json:"borrower_name"`
	BorrowerEmail      string     `db:"borrower_email" json:"borrower_email"`
	LenderName         string     `db:"lender_name" json:"lender_name"`
	LenderEmail        string     `db:"lender_email" json:"lender_email"`
	TotalAmountCents   int64      `db:"total_amount_cents" json:"total_amount_cents"`
	MonthlyAmountCents int64      `db:"monthly_amount_cents" json:"monthly_amount_cents"`
	Currency           string     `db:"currency" json:"currency"`
	StartDate          time.Time  `db:"start_date" json:"start_date"`
	ReminderDayOfMonth int        `db:"reminder_day_of_month" json:"reminder_day_of_month"`
	Status             string     `db:"status" json:"status"`
	CompletedAt        *time.Time `db:"completed_at" json:"completed_at"`
	CreatedAt          time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time  `db:"updated_at" json:"updated_at"`
}

type Payment struct {
	ID              string     `db:"id" json:"id"`
	LoanID          string     `db:"loan_id" json:"loan_id"`
	AmountCents     int64      `db:"amount_cents" json:"amount_cents"`
	PaidAt          time.Time  `db:"paid_at" json:"paid_at"`
	ProofObjectKey  *string    `db:"proof_object_key" json:"proof_object_key"`
	ProofFilename   *string    `db:"proof_filename" json:"proof_filename"`
	Note            *string    `db:"note" json:"note"`
	Status          string     `db:"status" json:"status"`
	RejectionReason *string    `db:"rejection_reason" json:"rejection_reason"`
	ReviewedAt      *time.Time `db:"reviewed_at" json:"reviewed_at"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type BalanceAdjustment struct {
	ID          string    `db:"id" json:"id"`
	LoanID      string    `db:"loan_id" json:"loan_id"`
	AmountCents int64     `db:"amount_cents" json:"amount_cents"`
	Note        *string   `db:"note" json:"note"`
	ActorType   string    `db:"actor_type" json:"actor_type"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type AuditEvent struct {
	ID           string    `db:"id" json:"id"`
	LoanID       string    `db:"loan_id" json:"loan_id"`
	ActorType    string    `db:"actor_type" json:"actor_type"`
	ActorDisplay string    `db:"actor_display" json:"actor_display"`
	Action       string    `db:"action" json:"action"`
	Payload      string    `db:"payload" json:"payload"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

const (
	PaymentStatusPending  = "pending"
	PaymentStatusApproved = "approved"
	PaymentStatusRejected = "rejected"

	LoanStatusActive    = "active"
	LoanStatusCompleted = "completed"
)
