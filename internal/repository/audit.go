package repository

import (
	"context"

	"github.com/dayn/dayne-be/internal/models"
	"github.com/jmoiron/sqlx"
)

type AuditRepo struct {
	db *sqlx.DB
}

func NewAuditRepo(db *sqlx.DB) *AuditRepo {
	return &AuditRepo{db: db}
}

func (r *AuditRepo) Create(ctx context.Context, event *models.AuditEvent) error {
	const q = `
		INSERT INTO dayne_audit_events (
			id, loan_id, actor_type, actor_display, action, payload
		)
		VALUES (
			:id, :loan_id, :actor_type, :actor_display, :action, :payload
		)
	`
	_, err := r.db.NamedExecContext(ctx, q, event)
	return err
}

func (r *AuditRepo) ListByLoanID(ctx context.Context, loanID string) ([]models.AuditEvent, error) {
	const q = `SELECT * FROM dayne_audit_events WHERE loan_id = $1 ORDER BY created_at DESC`
	var events []models.AuditEvent
	if err := r.db.SelectContext(ctx, &events, q, loanID); err != nil {
		return nil, err
	}
	return events, nil
}
