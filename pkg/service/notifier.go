package service

import (
	"notify-service/pkg/model"
)

// Notifier is the interface that all notification channels must implement.
type Notifier interface {
	// Send takes a message and a priority.
	// It returns an error if sending fails.
	Send(message string, priority model.Priority) error

	// Name returns the channel name (e.g., "EMAIL", "SMS")
	Name() string
}
