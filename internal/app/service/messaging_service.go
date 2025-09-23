package service

import (
	"gin_me/config"
	"gin_me/internal/app/service/messaging"
)

// MessagingService provides a unified interface for sending messages via different channels
type MessagingService struct {
	emailService messaging.EmailService
	smsService   messaging.SMSService
	messageQueue *messaging.MessageQueue
}

// NewMessagingService creates a new messaging service
func NewMessagingService(cfg *config.Config) *MessagingService {
	// Initialize email service
	emailSvc := messaging.NewEmailService(&cfg.Email)

	// Initialize SMS service
	smsSvc := messaging.NewSMSService(&cfg.SMS)

	// Create message queue with a buffer size of 100 messages per channel
	queue := messaging.NewMessageQueue(emailSvc, smsSvc, 100)

	// Start worker goroutines (2 workers for each channel)
	queue.Start(2)

	return &MessagingService{
		emailService: emailSvc,
		smsService:   smsSvc,
		messageQueue: queue,
	}
}

// SendEmail sends an email message
func (s *MessagingService) SendEmail(to, subject, body string) error {
	msg := messaging.Message{
		To:      to,
		Subject: subject,
		Body:    body,
	}
	return s.emailService.Send(msg)
}

// SendEmailAsync sends an email message asynchronously
func (s *MessagingService) SendEmailAsync(to, subject, body string) error {
	msg := messaging.Message{
		To:      to,
		Subject: subject,
		Body:    body,
	}
	return s.messageQueue.QueueEmail(msg)
}

// SendSMS sends an SMS message
func (s *MessagingService) SendSMS(to, body string) error {
	msg := messaging.Message{
		To:   to,
		Body: body,
	}
	return s.smsService.Send(msg)
}

// SendSMSAsync sends an SMS message asynchronously
func (s *MessagingService) SendSMSAsync(to, body string) error {
	msg := messaging.Message{
		To:   to,
		Body: body,
	}
	return s.messageQueue.QueueSMS(msg)
}

// ValidateEmail validates an email address format
func (s *MessagingService) ValidateEmail(email string) bool {
	return messaging.ValidateEmail(email)
}

// ValidatePhoneNumber validates a phone number format
func (s *MessagingService) ValidatePhoneNumber(phone string) bool {
	return messaging.ValidatePhoneNumber(phone)
}
