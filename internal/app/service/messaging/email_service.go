package messaging

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"

	"gin_me/config"
)

// EmailService implements the EmailService interface
type emailService struct {
	config *config.EmailConfig
	auth   smtp.Auth
}

// NewEmailService creates a new email service
func NewEmailService(cfg *config.EmailConfig) EmailService {
	var auth smtp.Auth
	if cfg.Username != "" && cfg.Password != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	return &emailService{
		config: cfg,
		auth:   auth,
	}
}

// Send sends an email synchronously
func (s *emailService) Send(msg Message) error {
	if !s.config.Enabled {
		return fmt.Errorf("email service is disabled")
	}

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	// Set up headers
	headers := make(map[string]string)
	headers["From"] = fmt.Sprintf("%s <%s>", s.config.FromName, s.config.From)
	headers["To"] = msg.To
	headers["Subject"] = msg.Subject
	headers["Content-Type"] = "text/html; charset=UTF-8"

	// Build the message
	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + msg.Body

	// Send the email
	if s.config.UseSSL {
		tlsConfig := &tls.Config{
			InsecureSkipVerify: false,
			ServerName:         s.config.Host,
		}

		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, s.config.Host)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer client.Quit()

		// Auth
		if s.auth != nil {
			if err := client.Auth(s.auth); err != nil {
				return fmt.Errorf("SMTP authentication failed: %w", err)
			}
		}

		// Set the sender and recipient
		if err := client.Mail(s.config.From); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}
		if err := client.Rcpt(msg.To); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		// Send the email body
		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("failed to send email data: %w", err)
		}
		defer w.Close()

		if _, err := w.Write([]byte(message)); err != nil {
			return fmt.Errorf("failed to write email body: %w", err)
		}

		return nil
	}

	// Non-SSL/TLS connection
	return smtp.SendMail(
		addr,
		s.auth,
		s.config.From,
		[]string{msg.To},
		[]byte(message),
	)
}

// SendAsync sends an email asynchronously
func (s *emailService) SendAsync(msg Message) error {
	if !s.config.Enabled {
		return fmt.Errorf("email service is disabled")
	}

	go func() {
		_ = s.Send(msg)
	}()

	return nil
}

// ValidateEmail validates an email address format
func ValidateEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}
