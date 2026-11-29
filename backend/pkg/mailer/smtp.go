package mailer

import (
	"context"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"
)

type Mailer struct {
	host        string
	port        string
	user        string
	pass        string
	from        string
	frontendURL string
}

func NewMailer() *Mailer {
	return &Mailer{
		host:        os.Getenv("SMTP_HOST"),
		port:        os.Getenv("SMTP_PORT"),
		user:        os.Getenv("SMTP_USER"),
		pass:        os.Getenv("SMTP_PASS"),
		from:        os.Getenv("SMTP_FROM"),
		frontendURL: strings.TrimRight(os.Getenv("FRONTEND_URL"), "/"),
	}
}

var DefaultMailer = NewMailer()

func SendVerificationEmail(ctx context.Context, toEmail, userName, token string) error {
	return DefaultMailer.SendVerificationEmail(ctx, toEmail, userName, token)
}

func SendPasswordResetEmail(ctx context.Context, toEmail, userName, token string) error {
	return DefaultMailer.SendPasswordResetEmail(ctx, toEmail, userName, token)
}

func (m *Mailer) SendVerificationEmail(ctx context.Context, toEmail, userName, token string) error {
	frontendURL := m.frontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	link := fmt.Sprintf("%s/verify-email?token=%s", frontendURL, token)

	if m.host == "" {
		log.Printf("[MAILER DEV] Verification email for %s (%s): %s", userName, toEmail, link)
		fmt.Printf("====================================================\n")
		fmt.Printf("[MAILER] Verification Link for %s (%s):\n%s\n", userName, toEmail, link)
		fmt.Printf("====================================================\n")
		return nil
	}

	from := m.from
	if from == "" {
		from = "no-reply@masjidgo.id"
	}

	port := m.port
	if port == "" {
		port = "587"
	}

	subject := "Verifikasi Email MasjidGo"
	body := fmt.Sprintf("Assalamu'alaikum %s,\n\nSilakan klik tautan berikut untuk memverifikasi akun MasjidGo Anda:\n%s\n\nTautan ini berlaku selama 24 jam.\n\nTerima kasih,\nTim MasjidGo", userName, link)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", from, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", m.host, port)
	var auth smtp.Auth
	if m.user != "" && m.pass != "" {
		auth = smtp.PlainAuth("", m.user, m.pass, m.host)
	}

	return smtp.SendMail(addr, auth, from, []string{toEmail}, []byte(msg))
}

func (m *Mailer) SendPasswordResetEmail(ctx context.Context, toEmail, userName, token string) error {
	frontendURL := m.frontendURL
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}
	link := fmt.Sprintf("%s/reset-password?token=%s", frontendURL, token)

	if m.host == "" {
		log.Printf("[MAILER DEV] Password reset email for %s (%s): %s (token: %s)", userName, toEmail, link, token)
		fmt.Printf("====================================================\n")
		fmt.Printf("[MAILER] Password Reset Link for %s (%s):\n%s\nToken: %s\n", userName, toEmail, link, token)
		fmt.Printf("====================================================\n")
		return nil
	}

	from := m.from
	if from == "" {
		from = "no-reply@masjidgo.id"
	}

	port := m.port
	if port == "" {
		port = "587"
	}

	subject := "Reset Kata Sandi MasjidGo"
	body := fmt.Sprintf("Assalamu'alaikum %s,\n\nSilakan klik tautan berikut untuk mengatur ulang kata sandi akun MasjidGo Anda:\n%s\n\nTautan ini berlaku selama 1 jam. Abaikan email ini jika Anda tidak merasa meminta reset kata sandi.\n\nTerima kasih,\nTim MasjidGo", userName, link)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", from, toEmail, subject, body)

	addr := fmt.Sprintf("%s:%s", m.host, port)
	var auth smtp.Auth
	if m.user != "" && m.pass != "" {
		auth = smtp.PlainAuth("", m.user, m.pass, m.host)
	}

	return smtp.SendMail(addr, auth, from, []string{toEmail}, []byte(msg))
}
