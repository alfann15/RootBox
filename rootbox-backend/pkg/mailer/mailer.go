package mailer

import (
	"context"
	"fmt"

	"github.com/alfanzaid/rootbox-backend/internal/utils"
	"github.com/sendgrid/sendgrid-go"
	sgmail "github.com/sendgrid/sendgrid-go/helpers/mail"
	"go.uber.org/zap"
)

// Mailer adalah abstraction untuk mengirim email.
// Ada 2 implementasi:
// - SendGridMailer: kirim via SendGrid API
// - LogMailer: print ke console (untuk dev tanpa SendGrid API key)
type Mailer interface {
	Send(ctx context.Context, email *Email) error
}

// =============================================================================
// SendGrid Mailer
// =============================================================================

type SendGridMailer struct {
	client    *sendgrid.Client
	fromEmail string
	fromName  string
}

// NewSendGridMailer membuat mailer SendGrid.
func NewSendGridMailer(apiKey, fromEmail, fromName string) *SendGridMailer {
	return &SendGridMailer{
		client:    sendgrid.NewSendClient(apiKey),
		fromEmail: fromEmail,
		fromName:  fromName,
	}
}

// Send kirim email via SendGrid API.
func (m *SendGridMailer) Send(ctx context.Context, email *Email) error {
	from := sgmail.NewEmail(m.fromName, m.fromEmail)
	to := sgmail.NewEmail("", email.To)
	msg := sgmail.NewSingleEmail(from, email.Subject, to, email.Text, email.HTML)

	resp, err := m.client.SendWithContext(ctx, msg)
	if err != nil {
		return fmt.Errorf("sendgrid send: %w", err)
	}

	if resp.StatusCode >= 400 {
		utils.Logger().Error("sendgrid error response",
			zap.Int("status", resp.StatusCode),
			zap.String("body", resp.Body),
			zap.String("to", email.To),
		)
		return fmt.Errorf("sendgrid returned status %d: %s", resp.StatusCode, resp.Body)
	}

	utils.Logger().Info("email sent via sendgrid",
		zap.String("to", email.To),
		zap.String("subject", email.Subject),
		zap.Int("status", resp.StatusCode),
	)
	return nil
}

// =============================================================================
// Log Mailer (untuk development tanpa SendGrid)
// =============================================================================

type LogMailer struct {
	fromEmail string
	fromName  string
}

// NewLogMailer membuat mailer yang hanya print ke log (development).
func NewLogMailer(fromEmail, fromName string) *LogMailer {
	return &LogMailer{fromEmail: fromEmail, fromName: fromName}
}

// Send print konten email ke log (tidak benar-benar kirim).
func (m *LogMailer) Send(_ context.Context, email *Email) error {
	utils.Logger().Info("=== EMAIL (LogMailer / not actually sent) ===",
		zap.String("from", fmt.Sprintf("%s <%s>", m.fromName, m.fromEmail)),
		zap.String("to", email.To),
		zap.String("subject", email.Subject),
		zap.String("text", email.Text),
	)
	return nil
}

// =============================================================================
// Factory
// =============================================================================

// New membuat mailer sesuai konfigurasi.
// Jika apiKey kosong, otomatis pakai LogMailer (untuk dev).
func New(apiKey, fromEmail, fromName string) Mailer {
	if apiKey == "" {
		utils.Logger().Warn("SendGrid API key not set, using LogMailer (emails will only be logged)")
		return NewLogMailer(fromEmail, fromName)
	}
	return NewSendGridMailer(apiKey, fromEmail, fromName)
}
