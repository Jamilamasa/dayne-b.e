package handlers

import (
	"crypto/subtle"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/dayn/dayne-be/internal/config"
	"github.com/dayn/dayne-be/internal/services"
	"github.com/gin-gonic/gin"
)

type CronHandler struct {
	svc *services.LoanService
	cfg *config.Config
}

func NewCronHandler(svc *services.LoanService, cfg *config.Config) *CronHandler {
	return &CronHandler{svc: svc, cfg: cfg}
}

type reminderRequest struct {
	Date string `json:"date"`
}

func (h *CronHandler) RunDueReminder(c *gin.Context) {
	if strings.TrimSpace(h.cfg.CronSecret) == "" {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "cron secret is not configured"})
		return
	}

	provided := c.GetHeader("X-Cron-Secret")
	if subtle.ConstantTimeCompare([]byte(provided), []byte(h.cfg.CronSecret)) != 1 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid cron secret"})
		return
	}

	var req reminderRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request payload"})
		return
	}

	runDate := time.Now().UTC()
	if strings.TrimSpace(req.Date) != "" {
		parsed, err := time.Parse("2006-01-02", req.Date)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "date must be YYYY-MM-DD"})
			return
		}
		runDate = parsed
	}

	sent, err := h.svc.SendDueReminders(c.Request.Context(), runDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send reminders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"date":        runDate.Format("2006-01-02"),
		"sent_count":  sent,
		"description": "Reminder email sent to lender and borrower for due loans",
	})
}
