package mailer

import (
	"bytes"
	"fmt"
	"html/template"
)

// TemplateData adalah data yang dilempar ke email template.
type TemplateData struct {
	AppName     string
	UserName    string
	ActionURL   string
	ExpiryHours int
	IPAddress   string
	UserAgent   string
}

// Email berisi konten email yang siap dikirim.
type Email struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

const (
	verifyEmailHTML = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: auto; padding: 20px;">
  <h2 style="color: #2563eb;">Welcome to {{.AppName}}!</h2>
  <p>Hi {{.UserName}},</p>
  <p>Thanks for registering. Please verify your email address by clicking the button below:</p>
  <p style="text-align: center; margin: 30px 0;">
    <a href="{{.ActionURL}}" style="background: #2563eb; color: #fff; padding: 12px 24px; text-decoration: none; border-radius: 6px;">Verify Email</a>
  </p>
  <p>Or copy this link to your browser:</p>
  <p style="word-break: break-all; color: #555; font-size: 13px;">{{.ActionURL}}</p>
  <p style="color: #888; font-size: 13px;">This link will expire in {{.ExpiryHours}} hours.</p>
  <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
  <p style="color: #888; font-size: 12px;">If you didn't create an account, you can safely ignore this email.</p>
</body>
</html>`

	verifyEmailText = `Hi {{.UserName}},

Welcome to {{.AppName}}!

Please verify your email address by clicking the link below:
{{.ActionURL}}

This link will expire in {{.ExpiryHours}} hours.

If you didn't create an account, you can safely ignore this email.
`

	resetPasswordHTML = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: auto; padding: 20px;">
  <h2 style="color: #dc2626;">Reset Your Password</h2>
  <p>Hi {{.UserName}},</p>
  <p>Someone requested a password reset for your {{.AppName}} account.</p>
  <p style="text-align: center; margin: 30px 0;">
    <a href="{{.ActionURL}}" style="background: #dc2626; color: #fff; padding: 12px 24px; text-decoration: none; border-radius: 6px;">Reset Password</a>
  </p>
  <p>Or copy this link to your browser:</p>
  <p style="word-break: break-all; color: #555; font-size: 13px;">{{.ActionURL}}</p>
  <p style="color: #888; font-size: 13px;">This link will expire in {{.ExpiryHours}} hours.</p>
  <hr style="border: none; border-top: 1px solid #eee; margin: 30px 0;">
  <p style="color: #888; font-size: 12px;">If you didn't request this, you can safely ignore this email. Your password will remain unchanged.</p>
</body>
</html>`

	resetPasswordText = `Hi {{.UserName}},

Someone requested a password reset for your {{.AppName}} account.

Reset your password using this link:
{{.ActionURL}}

This link will expire in {{.ExpiryHours}} hours.

If you didn't request this, you can safely ignore this email.
`

	passwordChangedHTML = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: auto; padding: 20px;">
  <h2 style="color: #059669;">Password Changed</h2>
  <p>Hi {{.UserName}},</p>
  <p>Your {{.AppName}} password was changed successfully.</p>
  {{if .IPAddress}}
  <p style="background: #f3f4f6; padding: 12px; border-radius: 6px; font-size: 13px;">
    <strong>IP Address:</strong> {{.IPAddress}}<br>
    <strong>Device:</strong> {{.UserAgent}}
  </p>
  {{end}}
  <p style="color: #dc2626; font-weight: bold;">If you didn't make this change, please contact support immediately and reset your password.</p>
</body>
</html>`

	passwordChangedText = `Hi {{.UserName}},

Your {{.AppName}} password was changed successfully.

{{if .IPAddress}}IP Address: {{.IPAddress}}
Device: {{.UserAgent}}{{end}}

If you didn't make this change, please contact support immediately.
`
)

// renderTemplate render template string dengan data, return hasilnya.
func renderTemplate(tmplStr string, data TemplateData) (string, error) {
	t, err := template.New("email").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// BuildVerifyEmail buat email verifikasi.
func BuildVerifyEmail(to string, data TemplateData) (*Email, error) {
	html, err := renderTemplate(verifyEmailHTML, data)
	if err != nil {
		return nil, err
	}
	text, err := renderTemplate(verifyEmailText, data)
	if err != nil {
		return nil, err
	}
	return &Email{
		To:      to,
		Subject: fmt.Sprintf("Verify your %s email address", data.AppName),
		HTML:    html,
		Text:    text,
	}, nil
}

// BuildResetPasswordEmail buat email reset password.
func BuildResetPasswordEmail(to string, data TemplateData) (*Email, error) {
	html, err := renderTemplate(resetPasswordHTML, data)
	if err != nil {
		return nil, err
	}
	text, err := renderTemplate(resetPasswordText, data)
	if err != nil {
		return nil, err
	}
	return &Email{
		To:      to,
		Subject: fmt.Sprintf("Reset your %s password", data.AppName),
		HTML:    html,
		Text:    text,
	}, nil
}

// BuildPasswordChangedEmail buat email notifikasi password changed.
func BuildPasswordChangedEmail(to string, data TemplateData) (*Email, error) {
	html, err := renderTemplate(passwordChangedHTML, data)
	if err != nil {
		return nil, err
	}
	text, err := renderTemplate(passwordChangedText, data)
	if err != nil {
		return nil, err
	}
	return &Email{
		To:      to,
		Subject: fmt.Sprintf("Your %s password was changed", data.AppName),
		HTML:    html,
		Text:    text,
	}, nil
}
