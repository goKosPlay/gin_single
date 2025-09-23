package messaging

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gin_me/config"
)

// SMSService implements the SMSService interface
type smsService struct {
	config *config.SMSConfig
}

// NewSMSService creates a new SMS service
func NewSMSService(cfg *config.SMSConfig) SMSService {
	return &smsService{
		config: cfg,
	}
}

// Send sends an SMS message synchronously
func (s *smsService) Send(msg Message) error {
	if !s.config.Enabled {
		return fmt.Errorf("SMS service is disabled")
	}

	if s.config.TestMode {
		// In test mode, just log the message instead of sending it
		fmt.Printf("[SMS TEST] To: %s, Body: %s\n", msg.To, msg.Body)
		return nil
	}

	switch strings.ToLower(s.config.Provider) {
	case "twilio":
		return s.sendViaTwilio(msg)
	default:
		return fmt.Errorf("unsupported SMS provider: %s", s.config.Provider)
	}
}

// SendAsync sends an SMS message asynchronously
func (s *smsService) SendAsync(msg Message) error {
	if !s.config.Enabled {
		return fmt.Errorf("SMS service is disabled")
	}

	go func() {
		_ = s.Send(msg)
	}()

	return nil
}

// sendViaTwilio sends an SMS using Twilio's API
func (s *smsService) sendViaTwilio(msg Message) error {
	if s.config.APIKey == "" || s.config.APISecret == "" {
		return fmt.Errorf("Twilio API credentials not configured")
	}

	// Twilio requires the phone number to be in E.164 format
	to := msg.To
	if !strings.HasPrefix(to, "+") {
		// Try to add a default country code if missing
		to = "+1" + to // Default to US/Canada
	}

	// Prepare the request data
	data := map[string]string{
		"To":   to,
		"From": s.config.FromNumber,
		"Body": msg.Body,
	}

	// Convert data to form URL encoded
	formData := make([]string, 0, len(data))
	for k, v := range data {
		formData = append(formData, fmt.Sprintf("%s=%s", k, v))
	}
	payload := strings.NewReader(strings.Join(formData, "&"))

	// Create request
	twilioURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", s.config.APIKey)
	req, err := http.NewRequest("POST", twilioURL, payload)
	if err != nil {
		return fmt.Errorf("failed to create Twilio request: %w", err)
	}

	// Set headers
	req.SetBasicAuth(s.config.APIKey, s.config.APISecret)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send SMS via Twilio: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var result map[string]interface{}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return fmt.Errorf("failed to decode Twilio error response: %w", err)
		}
		return fmt.Errorf("Twilio API error (%d): %v", resp.StatusCode, result)
	}

	return nil
}

// ValidatePhoneNumber performs basic phone number validation
func ValidatePhoneNumber(phone string) bool {
	// Remove all non-digit characters
	phone = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)

	// Check length (10 digits for US numbers, adjust as needed)
	return len(phone) >= 10 && len(phone) <= 15
}
