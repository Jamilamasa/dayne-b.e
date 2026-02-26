package repository

import (
	"context"

	"github.com/dayn/dayne-be/internal/models"
	"github.com/jmoiron/sqlx"
)

type AdjustmentRepo struct {
	db *sqlx.DB
}

func NewAdjustmentRepo(db *sqlx.DB) *AdjustmentRepo {
	return &AdjustmentRepo{db: db}
}

func (r *AdjustmentRepo) Create(ctx context.Context, adjustment *models.BalanceAdjustment) error {
	const q = `
		INSERT INTO dayne_balance_adjustments (
			id, loan_id, amount_cents, note, actor_type
		)
		VALUES (
			:id, :loan_id, :amount_cents, :note, :actor_type
		)
	`
	_, err := r.db.NamedExecContext(ctx, q, adjustment)
	return err
}

func (r *AdjustmentRepo) ListByLoanID(ctx context.Context, loanID string) ([]models.BalanceAdjustment, error) {
	const q = `SELECT * FROM dayne_balance_adjustments WHERE loan_id = $1 ORDER BY created_at DESC`
	var adjustments []models.BalanceAdjustment
	if err := r.db.SelectContext(ctx, &adjustments, q, loanID); err != nil {
		return nil, err
	}
	return adjustments, nil
}
