package services

import (
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

func appBaseURL() string {
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("APP_BASE_URL")), "/"); base != "" {
		return base
	}
	return "http://localhost:3008/auth"
}

func SendVerificationEmail(email string, token string) error {

	link := fmt.Sprintf(
		"%s/verify-email?token=%s",
		appBaseURL(),
		token,
	)

	body := fmt.Sprintf(
		"Please verify your email:\n\n%s",
		link,
	)

	auth := smtp.PlainAuth(
		"",
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
		os.Getenv("SMTP_HOST"),
	)

	return smtp.SendMail(
		os.Getenv("SMTP_HOST")+":"+os.Getenv("SMTP_PORT"),
		auth,
		os.Getenv("SMTP_USER"),
		[]string{email},
		[]byte("Subject: Verify Email\r\n\r\n"+body),
	)
}

func SendPasswordResetEmail(email string, token string) error {

	resetURL := fmt.Sprintf(
		"%s/reset-password?token=%s",
		appBaseURL(),
		token,
	)

	body := fmt.Sprintf(
		"Reset your password:\n\n%s",
		resetURL,
	)

	auth := smtp.PlainAuth(
		"",
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
		os.Getenv("SMTP_HOST"),
	)

	return smtp.SendMail(
		os.Getenv("SMTP_HOST")+":"+os.Getenv("SMTP_PORT"),
		auth,
		os.Getenv("SMTP_USER"),
		[]string{email},
		[]byte("Subject: Reset Password\r\n\r\n"+body),
	)
}
