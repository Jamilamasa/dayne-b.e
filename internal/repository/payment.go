package repository

import (
	"context"

	"github.com/dayn/dayne-be/internal/models"
	"github.com/jmoiron/sqlx"
)

type PaymentRepo struct {
	db *sqlx.DB
}

func NewPaymentRepo(db *sqlx.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(ctx context.Context, payment *models.Payment) error {
	const q = `
		INSERT INTO dayne_payments (
			id, loan_id, amount_cents, paid_at, proof_object_key,
			proof_filename, note, status, rejection_reason, reviewed_at
		)
		VALUES (
			:id, :loan_id, :amount_cents, :paid_at, :proof_object_key,
			:proof_filename, :note, :status, :rejection_reason, :reviewed_at
		)
	`
	_, err := r.db.NamedExecContext(ctx, q, payment)
	return err
}

func (r *PaymentRepo) ListByLoanID(ctx context.Context, loanID string) ([]models.Payment, error) {
	const q = `SELECT * FROM dayne_payments WHERE loan_id = $1 ORDER BY paid_at DESC, created_at DESC`
	var payments []models.Payment
	if err := r.db.SelectContext(ctx, &payments, q, loanID); err != nil {
		return nil, err
	}
	return payments, nil
}

func (r *PaymentRepo) GetByIDAndLoanID(ctx context.Context, paymentID, loanID string) (*models.Payment, error) {
	const q = `SELECT * FROM dayne_payments WHERE id = $1 AND loan_id = $2`
	var payment models.Payment
	if err := r.db.GetContext(ctx, &payment, q, paymentID, loanID); err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepo) UpdateStatus(ctx context.Context, paymentID, loanID, status string, reason *string) (*models.Payment, error) {
	const q = `
		UPDATE dayne_payments
		SET status = $3,
			rejection_reason = $4,
			reviewed_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND loan_id = $2
		RETURNING *
	`
	var payment models.Payment
	if err := r.db.GetContext(ctx, &payment, q, paymentID, loanID, status, reason); err != nil {
		return nil, err
	}
	return &payment, nil
}
