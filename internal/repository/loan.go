package repository

import (
	"context"
	"time"

	"github.com/dayn/dayne-be/internal/models"
	"github.com/jmoiron/sqlx"
)

type LoanRepo struct {
	db *sqlx.DB
}

func NewLoanRepo(db *sqlx.DB) *LoanRepo {
	return &LoanRepo{db: db}
}

func (r *LoanRepo) Create(ctx context.Context, loan *models.Loan) error {
	const q = `
		INSERT INTO dayne_loans (
			id, public_token, manage_token, borrower_name, borrower_email,
			lender_name, lender_email, total_amount_cents, monthly_amount_cents,
			currency, start_date, reminder_day_of_month, status, completed_at, archived_token
		)
		VALUES (
			:id, :public_token, :manage_token, :borrower_name, :borrower_email,
			:lender_name, :lender_email, :total_amount_cents, :monthly_amount_cents,
			:currency, :start_date, :reminder_day_of_month, :status, :completed_at, :archived_token
		)
	`
	_, err := r.db.NamedExecContext(ctx, q, loan)
	return err
}

func (r *LoanRepo) GetByManageToken(ctx context.Context, token string) (*models.Loan, error) {
	const q = `SELECT * FROM dayne_loans WHERE manage_token = $1`
	var loan models.Loan
	if err := r.db.GetContext(ctx, &loan, q, token); err != nil {
		return nil, err
	}
	return &loan, nil
}

func (r *LoanRepo) GetByPublicToken(ctx context.Context, token string) (*models.Loan, error) {
	const q = `SELECT * FROM dayne_loans WHERE public_token = $1`
	var loan models.Loan
	if err := r.db.GetContext(ctx, &loan, q, token); err != nil {
		return nil, err
	}
	return &loan, nil
}

func (r *LoanRepo) GetByArchivedToken(ctx context.Context, token string) (*models.Loan, error) {
	const q = `SELECT * FROM dayne_loans WHERE archived_token = $1 AND status = 'completed'`
	var loan models.Loan
	if err := r.db.GetContext(ctx, &loan, q, token); err != nil {
		return nil, err
	}
	return &loan, nil
}

func (r *LoanRepo) MarkCompleted(ctx context.Context, loanID string, completedAt time.Time) (*models.Loan, error) {
	const q = `
		UPDATE dayne_loans
		SET status = 'completed',
			completed_at = $2,
			updated_at = NOW()
		WHERE id = $1 AND status <> 'completed'
		RETURNING *
	`
	var loan models.Loan
	if err := r.db.GetContext(ctx, &loan, q, loanID, completedAt); err != nil {
		return nil, err
	}
	return &loan, nil
}

func (r *LoanRepo) ListByReminderDay(ctx context.Context, day int) ([]models.Loan, error) {
	const q = `SELECT * FROM dayne_loans WHERE reminder_day_of_month = $1 AND status = 'active' ORDER BY created_at DESC`
	var loans []models.Loan
	if err := r.db.SelectContext(ctx, &loans, q, day); err != nil {
		return nil, err
	}
	return loans, nil
}
