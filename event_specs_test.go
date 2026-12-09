package ripple

import (
	"encoding/json"
	"testing"
)

func TestIsPredefinedEvent(t *testing.T) {
	t.Run("should return true for a predefined event name", func(t *testing.T) {
		if !IsPredefinedEvent("product_viewed") {
			t.Fatal("expected true")
		}
	})

	t.Run("should return true for every predefined event name", func(t *testing.T) {
		for _, name := range PredefinedEventNames {
			if !IsPredefinedEvent(name) {
				t.Fatalf("expected %q to be predefined", name)
			}
		}
	})

	t.Run("should return false for an unknown event name", func(t *testing.T) {
		if IsPredefinedEvent("custom_event") {
			t.Fatal("expected false")
		}
	})
}

func TestPredefinedPayloadSerialization(t *testing.T) {
	t.Run("should serialize the user_identified payload", func(t *testing.T) {
		payload := UserIdentifiedPayload{UserID: "u1", Traits: UserTraits{Email: "a@b.c"}}
		assertJSON(t, payload, `{"userId":"u1","traits":{"email":"a@b.c"}}`)
	})

	t.Run("should serialize the screened payload with optional fields omitted", func(t *testing.T) {
		payload := ScreenPayload{Title: "Home", URL: "https://example.com"}
		assertJSON(t, payload, `{"title":"Home","url":"https://example.com"}`)
	})

	t.Run("should serialize money with amount and currency", func(t *testing.T) {
		product := Product{
			ProductID: "p1",
			Price:     Money{Amount: 10.5, Currency: "USD"},
		}
		assertJSON(t, product, `{"productId":"p1","price":{"amount":10.5,"currency":"USD"}}`)
	})

	t.Run("should serialize a full order payload", func(t *testing.T) {
		payload := OrderCompletedPayload{
			Order: Order{
				OrderID:    "o1",
				TotalValue: Money{Amount: 20, Currency: "USD"},
				Products:   []Product{{ProductID: "p1", Price: Money{Amount: 20, Currency: "USD"}}},
			},
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		order := decoded["order"].(map[string]any)
		if order["orderId"] != "o1" || order["totalValue"] == nil || order["products"] == nil {
			t.Fatalf("unexpected order JSON: %v", order)
		}
	})

	t.Run("should serialize a challenge step payload", func(t *testing.T) {
		payload := ChallengeStepCompletedPayload{Challenge: Challenge{ChallengeID: "c1"}, Step: "2"}
		assertJSON(t, payload, `{"challenge":{"challengeId":"c1"},"step":"2"}`)
	})

	t.Run("should serialize a checkout payload with the in-progress order", func(t *testing.T) {
		payload := CheckoutStartedPayload{Checkout: Checkout{
			Step:  "1",
			Order: CheckoutOrder{TotalValue: Money{Amount: 1, Currency: "USD"}, Products: []Product{}},
		}}
		assertJSON(t, payload, `{"checkout":{"order":{"totalValue":{"amount":1,"currency":"USD"},"products":[]},"step":"1"}}`)
	})
}

func assertJSON(t *testing.T, value any, want string) {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != want {
		t.Fatalf("unexpected JSON\n got: %s\nwant: %s", raw, want)
	}
}
