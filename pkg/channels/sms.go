package channels

import (
	"fmt"
	"math/rand"
	"notify-service/pkg/errs"
	"notify-service/pkg/model"
	// "notify-service/pkg/service"  <-- REMOVE THIS LINE
	"time"
)

// SMSSender represents an SMS gateway.
type SMSSender struct {
	Phone string
}

// Send implements the Notifier interface.
func (s *SMSSender) Send(message string, priority model.Priority) error {
	// Simulate a random network failure to demonstrate Opaque Errors
	rand.Seed(time.Now().UnixNano())
	if rand.Intn(2) == 1 {
		return errs.NewTemporaryError("SMS Gateway Timeout - Please Retry")
	}

	fmt.Printf("[SMS Service] 📱 Sent to %s: [%s] %s\n", s.Phone, priority, message)
	return nil
}

func (s *SMSSender) Name() string {
	return "SMS"
}
