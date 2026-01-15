package channels

import (
	"fmt"
	"notify-service/pkg/model"
	"notify-service/pkg/service"
)

// EmailSender is a struct that holds configuration for emails.
type EmailSender struct {
	AdminEmail string
}

// Compile-time check to ensure EmailSender implements Notifier interface.
var _ service.Notifier = (*EmailSender)(nil)

func (e *EmailSender) Send(message string, priority model.Priority) error {
	// Simulate formatting logic
	template := "Subject: [%s] Alert\nBody: %s\nSent to: %s"
	fullMessage := fmt.Sprintf(template, priority, message, e.AdminEmail)

	fmt.Printf("[Email Service] Sending...\n%s\n", fullMessage)
	return nil
}

func (e *EmailSender) Name() string {
	return "EMAIL"
}
