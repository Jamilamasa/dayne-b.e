package mailer

import (
	"fmt"
	"log"
	"strings"

	"github.com/dayn/dayne-be/internal/config"
	"github.com/go-resty/resty/v2"
)

type Recipient struct {
	Name  string
	Email string
}

type Mailer struct {
	cfg    *config.Config
	client *resty.Client
}

func New(cfg *config.Config) *Mailer {
	client := resty.New().
		SetBaseURL("https://api.brevo.com/v3").
		SetHeader("api-key", cfg.BrevoAPIKey).
		SetHeader("Content-Type", "application/json")
	return &Mailer{cfg: cfg, client: client}
}

func (m *Mailer) Enabled() bool {
	return m != nil && m.cfg != nil && m.cfg.BrevoEnabled()
}

func (m *Mailer) Send(to Recipient, subject, htmlBody string) error {
	if strings.TrimSpace(to.Email) == "" {
		return fmt.Errorf("recipient email is required")
	}
	if !m.Enabled() {
		log.Printf("[mailer disabled] subject=%s recipient=%s", subject, to.Email)
		return nil
	}

	payload := map[string]any{
		"sender": map[string]string{
			"name":  m.cfg.BrevoSenderName,
			"email": m.cfg.BrevoSenderEmail,
		},
		"to": []map[string]string{{
			"name":  strings.TrimSpace(to.Name),
			"email": strings.TrimSpace(strings.ToLower(to.Email)),
		}},
		"subject":     subject,
		"htmlContent": htmlBody,
	}

	resp, err := m.client.R().SetBody(payload).Post("/smtp/email")
	if err != nil {
		return fmt.Errorf("brevo send error: %w", err)
	}
	if resp.StatusCode() >= 400 {
		return fmt.Errorf("brevo API error %d: %s", resp.StatusCode(), resp.String())
	}
	return nil
}

func (m *Mailer) SendMany(recipients []Recipient, subject, htmlBody string) {
	for _, recipient := range recipients {
		if err := m.Send(recipient, subject, htmlBody); err != nil {
			log.Printf("email send failed for %s: %v", recipient.Email, err)
		}
	}
}
