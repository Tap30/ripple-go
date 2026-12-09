package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	ripple "github.com/Tap30/ripple-go"
	"github.com/Tap30/ripple-go/adapters"
)

const fileStoragePath = "ripple_events.json"

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	client, err := newClient()
	if err != nil {
		fmt.Printf("❌ Failed to create client: %v\n", err)
		return
	}
	defer client.Dispose()

	if err := client.Init(); err != nil {
		fmt.Printf("❌ Failed to initialize client: %v\n", err)
		return
	}

	fmt.Println("🎯 Ripple Interactive Client")
	fmt.Printf("Connected to: %s\n", endpoint())
	fmt.Println("Make sure `make server` is running in another terminal.")
	fmt.Println()

	for {
		showMenu()
		switch readInput("Choose an option: ") {
		case "1":
			run(func() error { return client.Track("simple_event", nil) })
		case "2":
			run(func() error {
				return client.Track("event_with_payload", map[string]any{
					"button": "checkout",
					"count":  3,
					"nested": map[string]any{"step": "payment"},
				})
			})
		case "3":
			run(func() error {
				client.SetMetadata("screen", "home")
				client.SetMetadata("appVersion", "2.1.0")
				fmt.Println("✅ Metadata set")
				return nil
			})
		case "4":
			metadata := client.GetMetadata()
			if metadata == nil {
				fmt.Println("ℹ️  No metadata set")
			} else {
				fmt.Printf("📋 %v\n", metadata)
			}
		case "5":
			userID := readInput("User ID: ")
			traits := ripple.UserTraits{Email: "user@example.com", FullName: "Playground User"}
			run(func() error { return client.Identify(userID, traits) })
		case "6":
			run(func() error {
				return client.Clicked(ripple.ClickedPayload{ElementID: "checkout_button", ElementType: "button"})
			})
		case "7":
			run(func() error { return client.Viewed(ripple.ViewedPayload{ElementID: "services_section"}) })
		case "8":
			run(func() error {
				return client.Screen(ripple.ScreenPayload{Title: "Checkout", URL: "https://shop.example.com/checkout"})
			})
		case "9":
			run(func() error {
				return client.Events().ProductViewed(ripple.ProductViewedPayload{
					Product: ripple.Product{
						ProductID:    "sku-1",
						ProductTitle: "Go SDK T-Shirt",
						Price:        ripple.Money{Amount: 19.99, Currency: "USD"},
						Quantity:     intPtr(1),
					},
				})
			})
		case "10":
			run(func() error {
				return client.Events().OrderCompleted(ripple.OrderCompletedPayload{
					Order: ripple.Order{
						OrderID:    "order-1",
						TotalValue: ripple.Money{Amount: 39.98, Currency: "USD"},
						Products: []ripple.Product{{
							ProductID: "sku-1",
							Price:     ripple.Money{Amount: 39.98, Currency: "USD"},
						}},
					},
				})
			})
		case "11":
			// The playground server returns 500 for this payload, exercising retry.
			run(func() error {
				return client.Track("retry_test", map[string]any{"trigger_error": true})
			})
		case "12":
			run(client.Flush)
		case "13":
			client.Dispose()
			fmt.Println("💤 Client disposed")
			if err := client.Init(); err != nil {
				fmt.Printf("❌ Re-init failed: %v\n", err)
			} else {
				fmt.Println("♻️  Client re-initialized")
			}
		case "14":
			fmt.Printf("🆔 anonymousId=%s userId=%s\n", client.GetAnonymousId(), deref(client.GetUserId()))
		case "15":
			fmt.Println("👋 Goodbye!")
			return
		default:
			fmt.Println("❌ Invalid option")
		}
		fmt.Println()
	}
}

func newClient() (*ripple.Client, error) {
	return ripple.NewClient(ripple.ClientConfig{
		APIKey:         "test-api-key",
		Endpoint:       endpoint(),
		BatchOptions:   ripple.BatchOptions{Interval: 5 * time.Second, Size: 5, MaxPayloadSize: 65536},
		RetryOptions:   ripple.RetryOptions{MaxAttempts: ripple.Int(2), MinDelay: 200 * time.Millisecond, MaxDelay: time.Second},
		MaxBufferSize:  50,
		EventTTL:       time.Hour,
		HTTPAdapter:    NewContextAwareHTTPAdapter(10 * time.Second),
		StorageAdapter: NewFileStorageAdapter(fileStoragePath),
		LoggerAdapter:  adapters.NewConsoleLoggerAdapter(adapters.LogLevelDebug),
	})
}

func endpoint() string {
	if value := os.Getenv("RIPPLE_ENDPOINT"); value != "" {
		return value
	}
	return "https://localhost:3000/events"
}

func showMenu() {
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("1.  Track simple event")
	fmt.Println("2.  Track event with payload")
	fmt.Println("3.  Set shared metadata")
	fmt.Println("4.  View metadata")
	fmt.Println("5.  Identify user")
	fmt.Println("6.  Clicked")
	fmt.Println("7.  Viewed")
	fmt.Println("8.  Screen")
	fmt.Println("9.  Product viewed (typed event)")
	fmt.Println("10. Order completed (typed event)")
	fmt.Println("11. Retry test (server returns 500)")
	fmt.Println("12. Flush")
	fmt.Println("13. Dispose and re-initialize")
	fmt.Println("14. Show identity")
	fmt.Println("15. Exit")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}

func readInput(prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "15"
	}
	return strings.TrimSpace(scanner.Text())
}

func run(fn func() error) {
	if err := fn(); err != nil {
		fmt.Printf("❌ %v\n", err)
		return
	}
	fmt.Println("✅ OK")
}

func deref(value *string) string {
	if value == nil {
		return "<nil>"
	}
	return *value
}

func intPtr(value int) *int {
	return &value
}
