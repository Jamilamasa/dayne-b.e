package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/dayn/dayne-be/internal/config"
	"github.com/dayn/dayne-be/internal/mailer"
	"github.com/dayn/dayne-be/internal/models"
	"github.com/dayn/dayne-be/internal/repository"
	"github.com/dayn/dayne-be/internal/storage"
	"github.com/google/uuid"
)

var (
	ErrLoanNotFound           = errors.New("loan not found")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrPaymentAlreadyReviewed = errors.New("payment is already reviewed")
	ErrProofUploadUnavailable = errors.New("proof upload is not configured")
	ErrLoanCompleted          = errors.New("loan is already completed and read-only")
)

const (
	auditActorBorrower = "borrower"
	auditActorLender   = "lender"
	auditActorSystem   = "system"
)

type LoanService struct {
	cfg         *config.Config
	loanRepo    *repository.LoanRepo
	paymentRepo *repository.PaymentRepo
	adjustRepo  *repository.AdjustmentRepo
	auditRepo   *repository.AuditRepo
	mailer      *mailer.Mailer
	storage     *storage.Client
}

func NewLoanService(
	cfg *config.Config,
	loanRepo *repository.LoanRepo,
	paymentRepo *repository.PaymentRepo,
	adjustRepo *repository.AdjustmentRepo,
	auditRepo *repository.AuditRepo,
	m *mailer.Mailer,
	st *storage.Client,
) *LoanService {
	return &LoanService{
		cfg:         cfg,
		loanRepo:    loanRepo,
		paymentRepo: paymentRepo,
		adjustRepo:  adjustRepo,
		auditRepo:   auditRepo,
		mailer:      m,
		storage:     st,
	}
}

type CreateLoanInput struct {
	BorrowerName       string
	BorrowerEmail      string
	LenderName         string
	LenderEmail        string
	TotalAmount        float64
	MonthlyPlanAmount  float64
	Currency           string
	StartDate          time.Time
	ReminderDayOfMonth int
}

type CreatePaymentInput struct {
	Amount         float64
	PaidAt         time.Time
	Note           *string
	ProofObjectKey *string
	ProofFilename  *string
}

type CreateWaiverInput struct {
	Amount float64
	Note   *string
}

type PresignProofInput struct {
	Filename    string
	ContentType string
	Size        int64
}

type LoanLinks struct {
	PublicURL  string  `json:"public_url"`
	ManageURL  *string `json:"manage_url,omitempty"`
	ArchiveURL *string `json:"archive_url,omitempty"`
}

type LoanData struct {
	ID                 string     `json:"id"`
	BorrowerName       string     `json:"borrower_name"`
	BorrowerEmail      string     `json:"borrower_email"`
	LenderName         string     `json:"lender_name"`
	LenderEmail        string     `json:"lender_email"`
	TotalAmount        float64    `json:"total_amount"`
	MonthlyPlanAmount  float64    `json:"monthly_plan_amount"`
	Currency           string     `json:"currency"`
	StartDate          time.Time  `json:"start_date"`
	ReminderDayOfMonth int        `json:"reminder_day_of_month"`
	Status             string     `json:"status"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type PaymentData struct {
	ID              string     `json:"id"`
	Amount          float64    `json:"amount"`
	PaidAt          time.Time  `json:"paid_at"`
	ProofObjectKey  *string    `json:"proof_object_key,omitempty"`
	ProofFilename   *string    `json:"proof_filename,omitempty"`
	Note            *string    `json:"note,omitempty"`
	Status          string     `json:"status"`
	RejectionReason *string    `json:"rejection_reason,omitempty"`
	ReviewedAt      *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type WaiverData struct {
	ID        string    `json:"id"`
	Amount    float64   `json:"amount"`
	Note      *string   `json:"note,omitempty"`
	ActorType string    `json:"actor_type"`
	CreatedAt time.Time `json:"created_at"`
}

type AuditEventData struct {
	ID           string                 `json:"id"`
	ActorType    string                 `json:"actor_type"`
	ActorDisplay string                 `json:"actor_display"`
	Action       string                 `json:"action"`
	Payload      map[string]interface{} `json:"payload"`
	CreatedAt    time.Time              `json:"created_at"`
}

type LoanSummary struct {
	TotalAmount             float64   `json:"total_amount"`
	TotalPaidSubmitted      float64   `json:"total_paid_submitted"`
	TotalPaidApproved       float64   `json:"total_paid_approved"`
	TotalWaived             float64   `json:"total_waived"`
	RemainingBalance        float64   `json:"remaining_balance"`
	PendingPaymentCount     int       `json:"pending_payment_count"`
	ProgressPercent         float64   `json:"progress_percent"`
	EstimatedCompletionDate time.Time `json:"estimated_completion_date"`
	NextReminderDate        time.Time `json:"next_reminder_date"`
}

type LoanDetails struct {
	Loan        LoanData         `json:"loan"`
	Payments    []PaymentData    `json:"payments"`
	Waivers     []WaiverData     `json:"waivers"`
	Summary     LoanSummary      `json:"summary"`
	Links       LoanLinks        `json:"links"`
	AuditEvents []AuditEventData `json:"audit_events"`
}

type PresignProofOutput struct {
	UploadURL    string `json:"upload_url"`
	ObjectKey    string `json:"object_key"`
	ExpiresInSec int64  `json:"expires_in"`
}

const maxProofUploadBytes int64 = 10 * 1024 * 1024

func (s *LoanService) CreateLoan(ctx context.Context, input CreateLoanInput) (*LoanDetails, error) {
	borrowerEmail, err := normalizeEmail(input.BorrowerEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid borrower email: %w", err)
	}
	lenderEmail, err := normalizeEmail(input.LenderEmail)
	if err != nil {
		return nil, fmt.Errorf("invalid lender email: %w", err)
	}

	totalCents, err := models.AmountToCents(input.TotalAmount)
	if err != nil {
		return nil, fmt.Errorf("invalid total amount: %w", err)
	}
	monthlyCents, err := models.AmountToCents(input.MonthlyPlanAmount)
	if err != nil {
		return nil, fmt.Errorf("invalid monthly payment plan: %w", err)
	}

	if monthlyCents > totalCents {
		monthlyCents = totalCents
	}

	startDate := input.StartDate
	if startDate.IsZero() {
		startDate = time.Now().UTC()
	}
	startDate = toUTCDate(startDate)

	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "USD"
	}
	if len(currency) != 3 {
		return nil, fmt.Errorf("currency must be a 3-letter code")
	}

	reminderDay := input.ReminderDayOfMonth
	if reminderDay == 0 {
		reminderDay = startDate.Day()
	}
	if reminderDay < 1 || reminderDay > 28 {
		return nil, fmt.Errorf("reminder_day_of_month must be between 1 and 28")
	}

	loan := &models.Loan{
		ID:                 uuid.NewString(),
		PublicToken:        uuid.NewString(),
		ManageToken:        uuid.NewString(),
		ArchivedToken:      uuid.NewString(),
		BorrowerName:       strings.TrimSpace(input.BorrowerName),
		BorrowerEmail:      borrowerEmail,
		LenderName:         strings.TrimSpace(input.LenderName),
		LenderEmail:        lenderEmail,
		TotalAmountCents:   totalCents,
		MonthlyAmountCents: monthlyCents,
		Currency:           currency,
		StartDate:          startDate,
		ReminderDayOfMonth: reminderDay,
		Status:             models.LoanStatusActive,
	}
	if loan.BorrowerName == "" || loan.LenderName == "" {
		return nil, fmt.Errorf("borrower_name and lender_name are required")
	}

	if err := s.loanRepo.Create(ctx, loan); err != nil {
		return nil, fmt.Errorf("create loan: %w", err)
	}

	s.recordAuditEvent(ctx, loan.ID, auditActorBorrower, loan.BorrowerEmail, "loan.created", map[string]interface{}{
		"total_amount":        models.CentsToAmount(loan.TotalAmountCents),
		"monthly_plan_amount": models.CentsToAmount(loan.MonthlyAmountCents),
		"currency":            loan.Currency,
		"start_date":          loan.StartDate.Format("2006-01-02"),
	})

	details, err := s.loadLoanDetails(ctx, loan, true)
	if err != nil {
		return nil, err
	}
	s.sendLoanCreatedEmail(details)
	return details, nil
}

func (s *LoanService) GetByManageToken(ctx context.Context, manageToken string) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByManageToken(ctx, strings.TrimSpace(manageToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}
	return s.loadLoanDetails(ctx, loan, true)
}

func (s *LoanService) GetByPublicToken(ctx context.Context, publicToken string) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByPublicToken(ctx, strings.TrimSpace(publicToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}
	return s.loadLoanDetails(ctx, loan, false)
}

func (s *LoanService) GetByArchiveToken(ctx context.Context, archivedToken string) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByArchivedToken(ctx, strings.TrimSpace(archivedToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load archived loan: %w", err)
	}
	return s.loadLoanDetails(ctx, loan, false)
}

func (s *LoanService) CreatePayment(ctx context.Context, manageToken string, input CreatePaymentInput) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByManageToken(ctx, strings.TrimSpace(manageToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}
	if loan.Status == models.LoanStatusCompleted {
		return nil, ErrLoanCompleted
	}

	amountCents, err := models.AmountToCents(input.Amount)
	if err != nil {
		return nil, fmt.Errorf("invalid payment amount: %w", err)
	}

	paidAt := input.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}
	paidAt = toUTCDate(paidAt)

	if input.ProofObjectKey != nil {
		proofKey := strings.TrimSpace(*input.ProofObjectKey)
		if proofKey == "" {
			input.ProofObjectKey = nil
		} else {
			if s.storage == nil {
				return nil, ErrProofUploadUnavailable
			}
			expectedPrefix := fmt.Sprintf("loans/%s/proofs/", loan.ID)
			if !strings.HasPrefix(proofKey, expectedPrefix) {
				return nil, fmt.Errorf("proof object key is invalid")
			}
			if _, err := s.storage.HeadObject(ctx, proofKey); err != nil {
				return nil, fmt.Errorf("proof file cannot be validated: %w", err)
			}
			input.ProofObjectKey = &proofKey
		}
	}

	payment := &models.Payment{
		ID:             uuid.NewString(),
		LoanID:         loan.ID,
		AmountCents:    amountCents,
		PaidAt:         paidAt,
		ProofObjectKey: input.ProofObjectKey,
		ProofFilename:  trimOptionalString(input.ProofFilename),
		Note:           trimOptionalString(input.Note),
		Status:         models.PaymentStatusPending,
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}

	s.recordAuditEvent(ctx, loan.ID, auditActorBorrower, loan.BorrowerEmail, "payment.recorded", map[string]interface{}{
		"payment_id": payment.ID,
		"amount":     models.CentsToAmount(payment.AmountCents),
		"currency":   loan.Currency,
		"paid_at":    payment.PaidAt.Format("2006-01-02"),
		"status":     payment.Status,
	})

	details, err := s.loadLoanDetails(ctx, loan, true)
	if err != nil {
		return nil, err
	}
	s.sendPaymentSubmittedEmail(details, payment)
	return details, nil
}

func (s *LoanService) ApprovePayment(ctx context.Context, publicToken, paymentID string) (*LoanDetails, error) {
	return s.reviewPayment(ctx, publicToken, paymentID, models.PaymentStatusApproved, nil)
}

func (s *LoanService) RejectPayment(ctx context.Context, publicToken, paymentID, reason string) (*LoanDetails, error) {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return nil, fmt.Errorf("rejection reason is required")
	}
	return s.reviewPayment(ctx, publicToken, paymentID, models.PaymentStatusRejected, &trimmed)
}

func (s *LoanService) CreateLoanWaiver(ctx context.Context, publicToken string, input CreateWaiverInput) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByPublicToken(ctx, strings.TrimSpace(publicToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}
	if loan.Status == models.LoanStatusCompleted {
		return nil, ErrLoanCompleted
	}

	amountCents, err := models.AmountToCents(input.Amount)
	if err != nil {
		return nil, fmt.Errorf("invalid waiver amount: %w", err)
	}

	payments, err := s.paymentRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load payments: %w", err)
	}
	adjustments, err := s.adjustRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load adjustments: %w", err)
	}
	summary := calculateSummary(loan, payments, adjustments, time.Now().UTC())
	remainingCents := int64(math.Round(summary.RemainingBalance * 100))
	if amountCents > remainingCents {
		return nil, fmt.Errorf("waiver amount cannot exceed remaining balance")
	}

	adjustment := &models.BalanceAdjustment{
		ID:          uuid.NewString(),
		LoanID:      loan.ID,
		AmountCents: amountCents,
		Note:        trimOptionalString(input.Note),
		ActorType:   auditActorLender,
	}
	if err := s.adjustRepo.Create(ctx, adjustment); err != nil {
		return nil, fmt.Errorf("create loan waiver: %w", err)
	}

	s.recordAuditEvent(ctx, loan.ID, auditActorLender, loan.LenderEmail, "loan.waiver_applied", map[string]interface{}{
		"waiver_id": adjustment.ID,
		"amount":    models.CentsToAmount(adjustment.AmountCents),
		"currency":  loan.Currency,
		"note":      adjustment.Note,
	})

	adjustments, err = s.adjustRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("reload adjustments: %w", err)
	}

	completedLoan, completedNow, err := s.maybeCompleteLoan(ctx, loan, payments, adjustments, auditActorLender, loan.LenderEmail)
	if err != nil {
		return nil, err
	}
	loan = completedLoan

	auditEvents, err := s.listAuditEvents(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load audit events: %w", err)
	}

	details := s.buildLoanDetails(loan, payments, adjustments, auditEvents, false)
	s.sendLoanWaiverEmail(details, adjustment)
	if completedNow {
		s.sendLoanCompletedEmail(details)
	}
	return details, nil
}

func (s *LoanService) reviewPayment(ctx context.Context, publicToken, paymentID, status string, reason *string) (*LoanDetails, error) {
	loan, err := s.loanRepo.GetByPublicToken(ctx, strings.TrimSpace(publicToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}
	if loan.Status == models.LoanStatusCompleted {
		return nil, ErrLoanCompleted
	}

	payment, err := s.paymentRepo.GetByIDAndLoanID(ctx, strings.TrimSpace(paymentID), loan.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, fmt.Errorf("load payment: %w", err)
	}
	if payment.Status != models.PaymentStatusPending {
		return nil, ErrPaymentAlreadyReviewed
	}

	payment, err = s.paymentRepo.UpdateStatus(ctx, payment.ID, loan.ID, status, reason)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, fmt.Errorf("update payment status: %w", err)
	}

	action := "payment.approved"
	if status == models.PaymentStatusRejected {
		action = "payment.rejected"
	}
	s.recordAuditEvent(ctx, loan.ID, auditActorLender, loan.LenderEmail, action, map[string]interface{}{
		"payment_id": payment.ID,
		"amount":     models.CentsToAmount(payment.AmountCents),
		"currency":   loan.Currency,
		"paid_at":    payment.PaidAt.Format("2006-01-02"),
		"status":     payment.Status,
		"reason":     reason,
	})

	payments, err := s.paymentRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load payments: %w", err)
	}
	adjustments, err := s.adjustRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load adjustments: %w", err)
	}

	completedLoan, completedNow, err := s.maybeCompleteLoan(ctx, loan, payments, adjustments, auditActorLender, loan.LenderEmail)
	if err != nil {
		return nil, err
	}
	loan = completedLoan

	auditEvents, err := s.listAuditEvents(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load audit events: %w", err)
	}

	details := s.buildLoanDetails(loan, payments, adjustments, auditEvents, false)
	s.sendPaymentReviewedEmail(details, payment)
	if completedNow {
		s.sendLoanCompletedEmail(details)
	}
	return details, nil
}

func (s *LoanService) maybeCompleteLoan(
	ctx context.Context,
	loan *models.Loan,
	payments []models.Payment,
	adjustments []models.BalanceAdjustment,
	actorType string,
	actorDisplay string,
) (*models.Loan, bool, error) {
	if loan.Status == models.LoanStatusCompleted {
		return loan, false, nil
	}

	var approvedCents int64
	pendingCount := 0
	for _, payment := range payments {
		if payment.Status == models.PaymentStatusApproved {
			approvedCents += payment.AmountCents
		}
		if payment.Status == models.PaymentStatusPending {
			pendingCount++
		}
	}

	var adjustedCents int64
	for _, adjustment := range adjustments {
		adjustedCents += adjustment.AmountCents
	}

	if approvedCents+adjustedCents < loan.TotalAmountCents || pendingCount > 0 {
		return loan, false, nil
	}

	completedAt := time.Now().UTC()
	completedLoan, err := s.loanRepo.MarkCompleted(ctx, loan.ID, completedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			loan.Status = models.LoanStatusCompleted
			loan.CompletedAt = &completedAt
			return loan, false, nil
		}
		return nil, false, fmt.Errorf("mark loan completed: %w", err)
	}

	s.recordAuditEvent(ctx, loan.ID, actorType, actorDisplay, "loan.completed", map[string]interface{}{
		"completed_at":    completedAt.Format(time.RFC3339),
		"approved_amount": models.CentsToAmount(approvedCents),
		"waived_amount":   models.CentsToAmount(adjustedCents),
		"currency":        loan.Currency,
	})

	return completedLoan, true, nil
}

func (s *LoanService) PresignProofUpload(ctx context.Context, manageToken string, input PresignProofInput) (*PresignProofOutput, error) {
	if s.storage == nil {
		return nil, ErrProofUploadUnavailable
	}
	loan, err := s.loanRepo.GetByManageToken(ctx, strings.TrimSpace(manageToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLoanNotFound
		}
		return nil, fmt.Errorf("load loan: %w", err)
	}

	if input.Size <= 0 || input.Size > maxProofUploadBytes {
		return nil, fmt.Errorf("file size must be between 1 byte and %d bytes", maxProofUploadBytes)
	}
	contentType := strings.TrimSpace(input.ContentType)
	if contentType == "" {
		return nil, fmt.Errorf("content_type is required")
	}

	objectKey, err := s.storage.BuildPaymentProofObjectKey(loan.ID, contentType)
	if err != nil {
		return nil, fmt.Errorf("unsupported content_type")
	}
	uploadURL, err := s.storage.PresignUpload(ctx, objectKey, contentType)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload URL: %w", err)
	}
	return &PresignProofOutput{
		UploadURL:    uploadURL,
		ObjectKey:    objectKey,
		ExpiresInSec: s.storage.Duration(),
	}, nil
}

func (s *LoanService) GetProofURLByManageToken(ctx context.Context, manageToken, paymentID string) (string, error) {
	loan, err := s.loanRepo.GetByManageToken(ctx, strings.TrimSpace(manageToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrLoanNotFound
		}
		return "", err
	}
	return s.getProofURL(ctx, loan.ID, paymentID)
}

func (s *LoanService) GetProofURLByPublicToken(ctx context.Context, publicToken, paymentID string) (string, error) {
	loan, err := s.loanRepo.GetByPublicToken(ctx, strings.TrimSpace(publicToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrLoanNotFound
		}
		return "", err
	}
	return s.getProofURL(ctx, loan.ID, paymentID)
}

func (s *LoanService) GetProofURLByArchiveToken(ctx context.Context, archivedToken, paymentID string) (string, error) {
	loan, err := s.loanRepo.GetByArchivedToken(ctx, strings.TrimSpace(archivedToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrLoanNotFound
		}
		return "", err
	}
	return s.getProofURL(ctx, loan.ID, paymentID)
}

func (s *LoanService) getProofURL(ctx context.Context, loanID, paymentID string) (string, error) {
	if s.storage == nil {
		return "", ErrProofUploadUnavailable
	}
	payment, err := s.paymentRepo.GetByIDAndLoanID(ctx, strings.TrimSpace(paymentID), loanID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrPaymentNotFound
		}
		return "", err
	}
	if payment.ProofObjectKey == nil {
		return "", fmt.Errorf("payment does not include proof document")
	}
	url, err := s.storage.PresignDownload(ctx, *payment.ProofObjectKey)
	if err != nil {
		return "", err
	}
	return url, nil
}

func (s *LoanService) SendDueReminders(ctx context.Context, onDate time.Time) (int, error) {
	date := toUTCDate(onDate)
	loans, err := s.loanRepo.ListByReminderDay(ctx, date.Day())
	if err != nil {
		return 0, fmt.Errorf("list loans by reminder day: %w", err)
	}

	sentCount := 0
	for _, loan := range loans {
		payments, err := s.paymentRepo.ListByLoanID(ctx, loan.ID)
		if err != nil {
			continue
		}
		adjustments, err := s.adjustRepo.ListByLoanID(ctx, loan.ID)
		if err != nil {
			continue
		}
		summary := calculateSummary(&loan, payments, adjustments, date)
		if summary.RemainingBalance <= 0 {
			continue
		}

		body := fmt.Sprintf("%s's payment is due, please reach out. Remaining balance: %s %.2f.", loan.BorrowerName, loan.Currency, summary.RemainingBalance)
		html := mailer.BuildSimpleEmail("Monthly Debt Reminder", body, "Open Loan Tracker", fmt.Sprintf("%s/loan/%s", s.cfg.WebBaseURL, loan.PublicToken))
		s.mailer.SendMany([]mailer.Recipient{
			{Name: loan.LenderName, Email: loan.LenderEmail},
			{Name: loan.BorrowerName, Email: loan.BorrowerEmail},
		}, "Debt payment reminder", html)

		s.recordAuditEvent(ctx, loan.ID, auditActorSystem, "system", "reminder.sent", map[string]interface{}{
			"date":              date.Format("2006-01-02"),
			"remaining_balance": summary.RemainingBalance,
			"currency":          loan.Currency,
		})
		sentCount++
	}

	return sentCount, nil
}

func (s *LoanService) loadLoanDetails(ctx context.Context, loan *models.Loan, includeManageLink bool) (*LoanDetails, error) {
	payments, err := s.paymentRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load payments: %w", err)
	}
	adjustments, err := s.adjustRepo.ListByLoanID(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load adjustments: %w", err)
	}
	auditEvents, err := s.listAuditEvents(ctx, loan.ID)
	if err != nil {
		return nil, fmt.Errorf("load audit events: %w", err)
	}
	return s.buildLoanDetails(loan, payments, adjustments, auditEvents, includeManageLink), nil
}

func (s *LoanService) listAuditEvents(ctx context.Context, loanID string) ([]models.AuditEvent, error) {
	if s.auditRepo == nil {
		return []models.AuditEvent{}, nil
	}
	return s.auditRepo.ListByLoanID(ctx, loanID)
}

func (s *LoanService) buildLoanDetails(
	loan *models.Loan,
	payments []models.Payment,
	adjustments []models.BalanceAdjustment,
	auditEvents []models.AuditEvent,
	includeManageLink bool,
) *LoanDetails {
	summary := calculateSummary(loan, payments, adjustments, time.Now().UTC())
	paymentData := make([]PaymentData, 0, len(payments))
	for _, payment := range payments {
		paymentData = append(paymentData, mapPayment(payment))
	}
	waiverData := make([]WaiverData, 0, len(adjustments))
	for _, adjustment := range adjustments {
		waiverData = append(waiverData, mapWaiver(adjustment))
	}

	eventData := make([]AuditEventData, 0, len(auditEvents))
	for _, event := range auditEvents {
		eventData = append(eventData, mapAuditEvent(event))
	}

	publicURL := fmt.Sprintf("%s/loan/%s", s.cfg.WebBaseURL, loan.PublicToken)
	manageURL := fmt.Sprintf("%s/manage/%s", s.cfg.WebBaseURL, loan.ManageToken)
	archiveURL := fmt.Sprintf("%s/loan/archive/%s", s.cfg.WebBaseURL, loan.ArchivedToken)

	links := LoanLinks{PublicURL: publicURL}
	if includeManageLink {
		links.ManageURL = &manageURL
	}
	if loan.Status == models.LoanStatusCompleted {
		links.ArchiveURL = &archiveURL
	}

	return &LoanDetails{
		Loan: LoanData{
			ID:                 loan.ID,
			BorrowerName:       loan.BorrowerName,
			BorrowerEmail:      loan.BorrowerEmail,
			LenderName:         loan.LenderName,
			LenderEmail:        loan.LenderEmail,
			TotalAmount:        models.CentsToAmount(loan.TotalAmountCents),
			MonthlyPlanAmount:  models.CentsToAmount(loan.MonthlyAmountCents),
			Currency:           loan.Currency,
			StartDate:          loan.StartDate,
			ReminderDayOfMonth: loan.ReminderDayOfMonth,
			Status:             loan.Status,
			CompletedAt:        loan.CompletedAt,
			CreatedAt:          loan.CreatedAt,
			UpdatedAt:          loan.UpdatedAt,
		},
		Payments:    paymentData,
		Waivers:     waiverData,
		Summary:     summary,
		Links:       links,
		AuditEvents: eventData,
	}
}

func mapPayment(payment models.Payment) PaymentData {
	return PaymentData{
		ID:              payment.ID,
		Amount:          models.CentsToAmount(payment.AmountCents),
		PaidAt:          payment.PaidAt,
		ProofObjectKey:  payment.ProofObjectKey,
		ProofFilename:   payment.ProofFilename,
		Note:            payment.Note,
		Status:          payment.Status,
		RejectionReason: payment.RejectionReason,
		ReviewedAt:      payment.ReviewedAt,
		CreatedAt:       payment.CreatedAt,
		UpdatedAt:       payment.UpdatedAt,
	}
}

func mapWaiver(adjustment models.BalanceAdjustment) WaiverData {
	return WaiverData{
		ID:        adjustment.ID,
		Amount:    models.CentsToAmount(adjustment.AmountCents),
		Note:      adjustment.Note,
		ActorType: adjustment.ActorType,
		CreatedAt: adjustment.CreatedAt,
	}
}

func mapAuditEvent(event models.AuditEvent) AuditEventData {
	payload := make(map[string]interface{})
	if strings.TrimSpace(event.Payload) != "" {
		if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
			payload = map[string]interface{}{"raw": event.Payload}
		}
	}
	return AuditEventData{
		ID:           event.ID,
		ActorType:    event.ActorType,
		ActorDisplay: event.ActorDisplay,
		Action:       event.Action,
		Payload:      payload,
		CreatedAt:    event.CreatedAt,
	}
}

func (s *LoanService) recordAuditEvent(
	ctx context.Context,
	loanID,
	actorType,
	actorDisplay,
	action string,
	payload map[string]interface{},
) {
	if s.auditRepo == nil {
		return
	}
	if strings.TrimSpace(actorDisplay) == "" {
		actorDisplay = "unknown"
	}
	if payload == nil {
		payload = map[string]interface{}{}
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		log.Printf("audit payload marshal failed: action=%s error=%v", action, err)
		return
	}

	event := &models.AuditEvent{
		ID:           uuid.NewString(),
		LoanID:       loanID,
		ActorType:    actorType,
		ActorDisplay: actorDisplay,
		Action:       action,
		Payload:      string(encoded),
	}
	if err := s.auditRepo.Create(ctx, event); err != nil {
		log.Printf("audit event write failed: loan_id=%s action=%s error=%v", loanID, action, err)
	}
}

func calculateSummary(loan *models.Loan, payments []models.Payment, adjustments []models.BalanceAdjustment, now time.Time) LoanSummary {
	var submittedCents int64
	var approvedCents int64
	var adjustedCents int64
	pending := 0
	latestPaymentDate := now

	for _, payment := range payments {
		if payment.PaidAt.After(latestPaymentDate) {
			latestPaymentDate = payment.PaidAt
		}
		if payment.Status != models.PaymentStatusRejected {
			submittedCents += payment.AmountCents
		}
		if payment.Status == models.PaymentStatusApproved {
			approvedCents += payment.AmountCents
		}
		if payment.Status == models.PaymentStatusPending {
			pending++
		}
	}
	for _, adjustment := range adjustments {
		adjustedCents += adjustment.AmountCents
	}

	remainingCents := loan.TotalAmountCents - submittedCents - adjustedCents
	if remainingCents < 0 {
		remainingCents = 0
	}

	progress := 0.0
	if loan.TotalAmountCents > 0 {
		progress = (float64(submittedCents+adjustedCents) / float64(loan.TotalAmountCents)) * 100
		if progress > 100 {
			progress = 100
		}
	}

	estimatedCompletion := now
	if loan.CompletedAt != nil {
		estimatedCompletion = toUTCDate(*loan.CompletedAt)
	} else if remainingCents == 0 {
		estimatedCompletion = latestPaymentDate
	} else if loan.MonthlyAmountCents > 0 {
		monthsLeft := int(math.Ceil(float64(remainingCents) / float64(loan.MonthlyAmountCents)))
		if monthsLeft < 1 {
			monthsLeft = 1
		}
		estimatedCompletion = toUTCDate(now).AddDate(0, monthsLeft, 0)
	}

	return LoanSummary{
		TotalAmount:             models.CentsToAmount(loan.TotalAmountCents),
		TotalPaidSubmitted:      models.CentsToAmount(submittedCents),
		TotalPaidApproved:       models.CentsToAmount(approvedCents),
		TotalWaived:             models.CentsToAmount(adjustedCents),
		RemainingBalance:        models.CentsToAmount(remainingCents),
		PendingPaymentCount:     pending,
		ProgressPercent:         math.Round(progress*100) / 100,
		EstimatedCompletionDate: estimatedCompletion,
		NextReminderDate:        nextReminderDate(now, loan.ReminderDayOfMonth),
	}
}

func nextReminderDate(now time.Time, reminderDay int) time.Time {
	date := toUTCDate(now)
	year, month, _ := date.Date()
	location := date.Location()
	candidate := time.Date(year, month, reminderDay, 0, 0, 0, 0, location)
	if date.After(candidate) {
		candidate = candidate.AddDate(0, 1, 0)
	}
	return candidate
}

func toUTCDate(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func normalizeEmail(value string) (string, error) {
	trimmed := strings.TrimSpace(strings.ToLower(value))
	if trimmed == "" {
		return "", fmt.Errorf("email is required")
	}
	if _, err := mail.ParseAddress(trimmed); err != nil {
		return "", fmt.Errorf("email format is invalid")
	}
	return trimmed, nil
}

func trimOptionalString(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *LoanService) sendLoanCreatedEmail(details *LoanDetails) {
	if s.mailer == nil {
		return
	}
	body := fmt.Sprintf(
		"A debt tracker has been created for %s. Total: %s %.2f, monthly plan: %s %.2f. Use the link below to track and review payments.",
		details.Loan.BorrowerName,
		details.Loan.Currency,
		details.Loan.TotalAmount,
		details.Loan.Currency,
		details.Loan.MonthlyPlanAmount,
	)
	html := mailer.BuildSimpleEmail("Debt Tracker Created", body, "View Loan", details.Links.PublicURL)
	s.mailer.SendMany([]mailer.Recipient{
		{Name: details.Loan.LenderName, Email: details.Loan.LenderEmail},
		{Name: details.Loan.BorrowerName, Email: details.Loan.BorrowerEmail},
	}, "Debt tracker created", html)
}

func (s *LoanService) sendPaymentSubmittedEmail(details *LoanDetails, payment *models.Payment) {
	if s.mailer == nil {
		return
	}
	body := fmt.Sprintf(
		"%s recorded a payment of %s %.2f on %s. Please review and approve or reject it.",
		details.Loan.BorrowerName,
		details.Loan.Currency,
		models.CentsToAmount(payment.AmountCents),
		payment.PaidAt.Format("2006-01-02"),
	)
	html := mailer.BuildSimpleEmail("Payment submitted for review", body, "Review payment", details.Links.PublicURL)
	s.mailer.SendMany([]mailer.Recipient{
		{Name: details.Loan.LenderName, Email: details.Loan.LenderEmail},
		{Name: details.Loan.BorrowerName, Email: details.Loan.BorrowerEmail},
	}, "New payment submitted", html)
}

func (s *LoanService) sendPaymentReviewedEmail(details *LoanDetails, payment *models.Payment) {
	if s.mailer == nil {
		return
	}
	statusLabel := strings.ToUpper(payment.Status[:1]) + payment.Status[1:]
	body := fmt.Sprintf(
		"A payment of %s %.2f dated %s was %s.",
		details.Loan.Currency,
		models.CentsToAmount(payment.AmountCents),
		payment.PaidAt.Format("2006-01-02"),
		strings.ToLower(statusLabel),
	)
	if payment.RejectionReason != nil {
		body += fmt.Sprintf(" Rejection reason: %s.", *payment.RejectionReason)
	}
	html := mailer.BuildSimpleEmail("Payment review update", body, "Open tracker", details.Links.PublicURL)
	s.mailer.SendMany([]mailer.Recipient{
		{Name: details.Loan.LenderName, Email: details.Loan.LenderEmail},
		{Name: details.Loan.BorrowerName, Email: details.Loan.BorrowerEmail},
	}, fmt.Sprintf("Payment %s", strings.ToLower(statusLabel)), html)
}

func (s *LoanService) sendLoanWaiverEmail(details *LoanDetails, adjustment *models.BalanceAdjustment) {
	if s.mailer == nil {
		return
	}
	body := fmt.Sprintf(
		"A lender waiver of %s %.2f was applied. Updated remaining balance: %s %.2f.",
		details.Loan.Currency,
		models.CentsToAmount(adjustment.AmountCents),
		details.Loan.Currency,
		details.Summary.RemainingBalance,
	)
	html := mailer.BuildSimpleEmail("Loan waiver applied", body, "Open tracker", details.Links.PublicURL)
	s.mailer.SendMany([]mailer.Recipient{
		{Name: details.Loan.LenderName, Email: details.Loan.LenderEmail},
		{Name: details.Loan.BorrowerName, Email: details.Loan.BorrowerEmail},
	}, "Loan waiver applied", html)
}

func (s *LoanService) sendLoanCompletedEmail(details *LoanDetails) {
	if s.mailer == nil {
		return
	}
	archiveURL := details.Links.PublicURL
	if details.Links.ArchiveURL != nil {
		archiveURL = *details.Links.ArchiveURL
	}
	body := fmt.Sprintf(
		"%s's loan is now fully completed and archived. Final paid amount: %s %.2f. Use the archive link to view immutable history.",
		details.Loan.BorrowerName,
		details.Loan.Currency,
		details.Summary.TotalPaidApproved,
	)
	html := mailer.BuildSimpleEmail("Loan completed", body, "Open archived record", archiveURL)
	s.mailer.SendMany([]mailer.Recipient{
		{Name: details.Loan.LenderName, Email: details.Loan.LenderEmail},
		{Name: details.Loan.BorrowerName, Email: details.Loan.BorrowerEmail},
	}, "Loan completed and archived", html)
}
