package main

import (
	"fmt"
	"notify-service/pkg/channels"
	"notify-service/pkg/errs"
	"notify-service/pkg/model"
	"notify-service/pkg/service"
	"time"
)

func main() {
	// 1. Setup our channels (Structs)
	// We can treat them all as type 'service.Notifier'
	notifiers := []service.Notifier{
		&channels.EmailSender{AdminEmail: "admin@company.com"},
		&channels.SMSSender{Phone: "+1-555-0199"},
	}

	// 2. The Message to send
	msg := "Server CPU is at 99%"
	prio := model.PriorityHigh

	fmt.Println("--- Starting Notification Broadcast ---")

	// 3. Iterate and Polymorphism
	for _, n := range notifiers {
		fmt.Printf("\nAttempting to send via %s...\n", n.Name())

		err := n.Send(msg, prio)

		if err != nil {
			// 4. Opaque Error Handling Logic
			// We don't check 'if err == SMSConnectionError'.
			// We check 'Is this error Temporary?'
			if errs.IsTemporary(err) {
				fmt.Printf("⚠️  Error: %v. Retrying in 1 second...\n", err)
				time.Sleep(1 * time.Second)

				// Simple Retry Logic
				retryErr := n.Send(msg, prio)
				if retryErr != nil {
					fmt.Printf("❌ Failed after retry: %v\n", retryErr)
				}
			} else {
				// Fatal error
				fmt.Printf("❌ Critical Error: %v\n", err)
			}
		} else {
			fmt.Println("✅ Success!")
		}
	}

	fmt.Println("\n--- Broadcast Finished ---")
}
