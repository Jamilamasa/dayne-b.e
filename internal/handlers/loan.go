package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dayn/dayne-be/internal/services"
	"github.com/gin-gonic/gin"
)

type LoanHandler struct {
	svc *services.LoanService
}

func NewLoanHandler(svc *services.LoanService) *LoanHandler {
	return &LoanHandler{svc: svc}
}

type createLoanRequest struct {
	BorrowerName       string  `json:"borrower_name" binding:"required"`
	BorrowerEmail      string  `json:"borrower_email" binding:"required,email"`
	LenderName         string  `json:"lender_name" binding:"required"`
	LenderEmail        string  `json:"lender_email" binding:"required,email"`
	TotalAmount        float64 `json:"total_amount" binding:"required"`
	MonthlyPlanAmount  float64 `json:"monthly_plan_amount" binding:"required"`
	Currency           string  `json:"currency"`
	StartDate          string  `json:"start_date"`
	ReminderDayOfMonth int     `json:"reminder_day_of_month"`
}

func (h *LoanHandler) CreateLoan(c *gin.Context) {
	var req createLoanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	startDate := time.Time{}
	if strings.TrimSpace(req.StartDate) != "" {
		parsed, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must be in YYYY-MM-DD format"})
			return
		}
		startDate = parsed
	}

	details, err := h.svc.CreateLoan(c.Request.Context(), services.CreateLoanInput{
		BorrowerName:       req.BorrowerName,
		BorrowerEmail:      req.BorrowerEmail,
		LenderName:         req.LenderName,
		LenderEmail:        req.LenderEmail,
		TotalAmount:        req.TotalAmount,
		MonthlyPlanAmount:  req.MonthlyPlanAmount,
		Currency:           req.Currency,
		StartDate:          startDate,
		ReminderDayOfMonth: req.ReminderDayOfMonth,
	})
	if err != nil {
		h.respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, details)
}

func (h *LoanHandler) GetManageLoan(c *gin.Context) {
	details, err := h.svc.GetByManageToken(c.Request.Context(), c.Param("manageToken"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}

func (h *LoanHandler) GetPublicLoan(c *gin.Context) {
	details, err := h.svc.GetByPublicToken(c.Request.Context(), c.Param("publicToken"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}

func (h *LoanHandler) GetArchivedLoan(c *gin.Context) {
	details, err := h.svc.GetByArchiveToken(c.Request.Context(), c.Param("archivedToken"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}

type createPaymentRequest struct {
	Amount         float64 `json:"amount" binding:"required"`
	PaidAt         string  `json:"paid_at"`
	Note           *string `json:"note"`
	ProofObjectKey *string `json:"proof_object_key"`
	ProofFilename  *string `json:"proof_filename"`
}

func (h *LoanHandler) CreatePayment(c *gin.Context) {
	var req createPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	paidAt := time.Time{}
	if strings.TrimSpace(req.PaidAt) != "" {
		parsed, err := time.Parse("2006-01-02", req.PaidAt)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "paid_at must be in YYYY-MM-DD format"})
			return
		}
		paidAt = parsed
	}

	details, err := h.svc.CreatePayment(c.Request.Context(), c.Param("manageToken"), services.CreatePaymentInput{
		Amount:         req.Amount,
		PaidAt:         paidAt,
		Note:           req.Note,
		ProofObjectKey: req.ProofObjectKey,
		ProofFilename:  req.ProofFilename,
	})
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, details)
}

type presignProofRequest struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type" binding:"required"`
	Size        int64  `json:"size" binding:"required"`
}

func (h *LoanHandler) PresignProofUpload(c *gin.Context) {
	var req presignProofRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	output, err := h.svc.PresignProofUpload(c.Request.Context(), c.Param("manageToken"), services.PresignProofInput{
		Filename:    req.Filename,
		ContentType: req.ContentType,
		Size:        req.Size,
	})
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, output)
}

func (h *LoanHandler) GetProofURLForManage(c *gin.Context) {
	url, err := h.svc.GetProofURLByManageToken(c.Request.Context(), c.Param("manageToken"), c.Param("paymentID"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *LoanHandler) GetProofURLForPublic(c *gin.Context) {
	url, err := h.svc.GetProofURLByPublicToken(c.Request.Context(), c.Param("publicToken"), c.Param("paymentID"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *LoanHandler) GetProofURLForArchive(c *gin.Context) {
	url, err := h.svc.GetProofURLByArchiveToken(c.Request.Context(), c.Param("archivedToken"), c.Param("paymentID"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

func (h *LoanHandler) ApprovePayment(c *gin.Context) {
	details, err := h.svc.ApprovePayment(c.Request.Context(), c.Param("publicToken"), c.Param("paymentID"))
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}

type rejectPaymentRequest struct {
	Reason string `json:"reason" binding:"required"`
}

func (h *LoanHandler) RejectPayment(c *gin.Context) {
	var req rejectPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason is required"})
		return
	}
	details, err := h.svc.RejectPayment(c.Request.Context(), c.Param("publicToken"), c.Param("paymentID"), req.Reason)
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}

type createWaiverRequest struct {
	Amount float64 `json:"amount" binding:"required"`
	Note   *string `json:"note"`
}

func (h *LoanHandler) CreateLoanWaiver(c *gin.Context) {
	var req createWaiverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	details, err := h.svc.CreateLoanWaiver(c.Request.Context(), c.Param("publicToken"), services.CreateWaiverInput{
		Amount: req.Amount,
		Note:   req.Note,
	})
	if err != nil {
		h.respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, details)
}

func (h *LoanHandler) respondServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrLoanNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "loan not found"})
	case errors.Is(err, services.ErrPaymentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "payment not found"})
	case errors.Is(err, services.ErrPaymentAlreadyReviewed):
		c.JSON(http.StatusConflict, gin.H{"error": "payment has already been reviewed"})
	case errors.Is(err, services.ErrProofUploadUnavailable):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "proof upload is not configured"})
	case errors.Is(err, services.ErrLoanCompleted):
		c.JSON(http.StatusConflict, gin.H{"error": "loan is completed and read-only"})
	default:
		if strings.Contains(strings.ToLower(err.Error()), "invalid") || strings.Contains(strings.ToLower(err.Error()), "required") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
