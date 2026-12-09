package ripple

import (
	"strings"
	"testing"
)

func TestEventsNamespace(t *testing.T) {
	t.Run("should track every predefined event with the predefined schema version", func(t *testing.T) {
		http := &fakeHTTP{}
		logger := &fakeLogger{}
		client := newTestClient(t, http, &fakeStorage{}, func(c *ClientConfig) {
			c.LoggerAdapter = logger
			c.BatchOptions.Size = 100
			c.MaxBufferSize = 100
		})

		product := Product{ProductID: "p1", Price: Money{Amount: 1, Currency: "USD"}}
		order := Order{OrderID: "o1", TotalValue: Money{Amount: 1, Currency: "USD"}, Products: []Product{product}}
		checkout := Checkout{Step: "1", Order: CheckoutOrder{TotalValue: Money{Amount: 1, Currency: "USD"}, Products: []Product{}}}
		campaign := &Campaign{Source: "s", Medium: "m"}
		money := Money{Amount: 1, Currency: "USD"}
		address := Address{FullAddress: "a", City: "c"}
		shipping := Shipping{Price: money, Method: "std", Destination: address}
		coupon := Coupon{Code: "C1", Amount: money}
		payment := Payment{PaymentID: "pay1", Method: "card", Value: money}
		referral := Referral{ReferralCode: "R1"}
		incentive := Incentive{IncentiveID: "i1", Type: "points", Reward: Reward{Amount: 1, Unit: "p"}}
		challenge := Challenge{ChallengeID: "ch1"}
		invoice := Order{
			OrderID: "o1", TotalValue: money, Products: []Product{product},
			Shipping: &shipping, Incentives: []Incentive{incentive},
		}
		_ = invoice

		calls := map[string]func() error{
			"app_state_changed": func() error { return client.Events().AppStateChanged(AppStateChangedPayload{NewState: AppStateOpened}) },
			"product_clicked":   func() error { return client.Events().ProductClicked(ProductClickedPayload{Product: product}) },
			"product_viewed":    func() error { return client.Events().ProductViewed(ProductViewedPayload{Product: product}) },
			"product_shared":    func() error { return client.Events().ProductShared(ProductSharedPayload{Product: product}) },
			"products_searched": func() error { return client.Events().ProductsSearched(ProductsSearchedPayload{Query: "q"}) },
			"product_list_viewed": func() error {
				return client.Events().ProductListViewed(ProductListViewedPayload{Products: []Product{product}})
			},
			"product_list_filtered": func() error {
				return client.Events().ProductListFiltered(ProductListFilteredPayload{Filters: []Filter{{Key: "k", Value: "v"}}, Sorts: []Sort{{Key: "k", Value: "asc"}}, Products: []Product{product}})
			},
			"product_reviewed": func() error {
				return client.Events().ProductReviewed(ProductReviewedPayload{Product: product, ReviewID: "r", Rating: 5})
			},
			"product_added_to_wishlist": func() error { return client.Events().ProductAddedToWishlist(ProductWishlistPayload{Product: product}) },
			"product_removed_from_wishlist": func() error {
				return client.Events().ProductRemovedFromWishlist(ProductWishlistPayload{Product: product})
			},
			"product_added_to_cart": func() error {
				return client.Events().ProductAddedToCart(CartModificationPayload{Cart: Cart{Products: []Product{product}}, Product: product})
			},
			"product_removed_from_cart": func() error {
				return client.Events().ProductRemovedFromCart(CartModificationPayload{Cart: Cart{Products: []Product{product}}, Product: product})
			},
			"cart_viewed": func() error {
				return client.Events().CartViewed(CartViewedPayload{Cart: Cart{Products: []Product{product}}})
			},
			"cart_emptied": func() error {
				return client.Events().CartEmptied(CartEmptiedPayload{Cart: Cart{Products: []Product{}}})
			},
			"checkout_started":        func() error { return client.Events().CheckoutStarted(CheckoutStartedPayload{Checkout: checkout}) },
			"checkout_step_viewed":    func() error { return client.Events().CheckoutStepViewed(CheckoutStepPayload{Checkout: checkout}) },
			"checkout_step_completed": func() error { return client.Events().CheckoutStepCompleted(CheckoutStepPayload{Checkout: checkout}) },
			"order_completed": func() error {
				return client.Events().OrderCompleted(OrderCompletedPayload{Order: order, Campaign: campaign})
			},
			"order_failed":    func() error { return client.Events().OrderFailed(OrderFailedPayload{Order: order, Reason: "r"}) },
			"order_cancelled": func() error { return client.Events().OrderCancelled(OrderCancelledPayload{Order: order}) },
			"order_shipped":   func() error { return client.Events().OrderShipped(OrderShippedPayload{Order: order}) },
			"order_refunded":  func() error { return client.Events().OrderRefunded(OrderRefundedPayload{Order: order}) },
			"order_updated":   func() error { return client.Events().OrderUpdated(OrderUpdatedPayload{Order: order}) },
			"order_product_fulfilled": func() error {
				return client.Events().OrderProductFulfilled(OrderProductFulfilledPayload{Order: order, Product: product})
			},
			"order_product_returned": func() error {
				return client.Events().OrderProductReturned(OrderProductReturnedPayload{Order: order, Product: product, Reason: "r", TotalReturnedValue: money})
			},
			"order_fulfillment_status_updated": func() error {
				return client.Events().OrderFulfillmentStatusUpdated(OrderFulfillmentStatusUpdatedPayload{Order: order, NewStatus: "shipped"})
			},
			"order_reviewed": func() error {
				return client.Events().OrderReviewed(OrderReviewedPayload{Order: order, ReviewID: "r", Rating: 4})
			},
			"coupon_entered": func() error {
				return client.Events().CouponEntered(CouponEnteredRemovedPayload{Coupon: coupon, Checkout: checkout})
			},
			"coupon_removed": func() error {
				return client.Events().CouponRemoved(CouponEnteredRemovedPayload{Coupon: coupon, Checkout: checkout})
			},
			"coupon_denied": func() error {
				return client.Events().CouponDenied(CouponDeniedPayload{Coupon: coupon, Checkout: checkout, Reason: "r"})
			},
			"promotion_viewed":   func() error { return client.Events().PromotionViewed(PromotionPayload{PromotionID: "pr"}) },
			"promotion_clicked":  func() error { return client.Events().PromotionClicked(PromotionPayload{PromotionID: "pr"}) },
			"payment_authorized": func() error { return client.Events().PaymentAuthorized(PaymentAuthorizedPayload{Payment: payment}) },
			"payment_captured":   func() error { return client.Events().PaymentCaptured(PaymentCapturedPayload{Payment: payment}) },
			"payment_failed":     func() error { return client.Events().PaymentFailed(PaymentFailedPayload{Payment: payment}) },
			"payment_refunded": func() error {
				return client.Events().PaymentRefunded(PaymentRefundedPayload{Payment: payment, ReturnedAmount: money})
			},
			"referral_shared":    func() error { return client.Events().ReferralShared(ReferralSharedPayload{Referral: referral}) },
			"referral_applied":   func() error { return client.Events().ReferralApplied(ReferralAppliedPayload{Referral: referral}) },
			"incentive_granted":  func() error { return client.Events().IncentiveGranted(IncentiveGrantedPayload{Incentive: incentive}) },
			"incentive_redeemed": func() error { return client.Events().IncentiveRedeemed(IncentiveRedeemedPayload{Incentive: incentive}) },
			"incentive_claimed":  func() error { return client.Events().IncentiveClaimed(IncentiveClaimedPayload{Incentive: incentive}) },
			"incentive_expired":  func() error { return client.Events().IncentiveExpired(IncentiveExpiredPayload{Incentive: incentive}) },
			"challenge_started":  func() error { return client.Events().ChallengeStarted(ChallengeStartedPayload{Challenge: challenge}) },
			"challenge_completed": func() error {
				return client.Events().ChallengeCompleted(ChallengeCompletedPayload{Challenge: challenge})
			},
			"challenge_step_completed": func() error {
				return client.Events().ChallengeStepCompleted(ChallengeStepCompletedPayload{Challenge: challenge, Step: "1"})
			},
		}

		for _, call := range calls {
			if err := call(); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		}

		if err := client.Flush(); err != nil {
			t.Fatalf("flush: %v", err)
		}

		events := http.sentEvents()
		if len(events) != len(calls) {
			t.Fatalf("expected %d events, got %d", len(calls), len(events))
		}

		seen := map[string]bool{}
		for _, event := range events {
			seen[event.Name] = true
			if event.SchemaVersion == nil || *event.SchemaVersion != PredefinedSchemaVersion {
				t.Fatalf("event %q missing schema version", event.Name)
			}
			if !IsPredefinedEvent(event.Name) {
				t.Fatalf("event %q is not predefined", event.Name)
			}
		}
		for name := range calls {
			if !seen[name] {
				t.Fatalf("event %q was not tracked", name)
			}
		}
		if logger.warnCount() != 0 {
			t.Fatalf("unexpected warnings: %v", logger.warnings)
		}
	})

	t.Run("should warn for deprecated app states", func(t *testing.T) {
		logger := &fakeLogger{}
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{}, func(c *ClientConfig) {
			c.LoggerAdapter = logger
		})
		previous := AppStateOpened
		if err := client.Events().AppStateChanged(AppStateChangedPayload{NewState: AppStateBackground, PreviousState: &previous}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if logger.warnCount() != 1 {
			t.Fatalf("expected one warning, got %v", logger.warnings)
		}
		if !strings.Contains(logger.warnings[0], "deprecated") {
			t.Fatalf("unexpected warning %q", logger.warnings[0])
		}
	})

	t.Run("should attach the payload to the event", func(t *testing.T) {
		http := &fakeHTTP{}
		client := newTestClient(t, http, &fakeStorage{})
		if err := client.Events().ProductViewed(ProductViewedPayload{Product: Product{ProductID: "p1", Price: Money{Amount: 2, Currency: "USD"}}}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := client.Flush(); err != nil {
			t.Fatalf("flush: %v", err)
		}
		events := http.sentEvents()
		if len(events) != 1 {
			t.Fatalf("expected 1 event, got %d", len(events))
		}
		product, ok := events[0].Payload["product"].(map[string]any)
		if !ok || product["productId"] != "p1" {
			t.Fatalf("unexpected payload %v", events[0].Payload)
		}
	})

	t.Run("should return an error when the payload cannot be marshaled", func(t *testing.T) {
		client := newTestClient(t, &fakeHTTP{}, &fakeStorage{})
		if err := client.Events().ProductViewed(ProductViewedPayload{Product: Product{
			ProductID:        "p1",
			CustomProperties: map[string]any{"bad": make(chan int)},
		}}); err == nil {
			t.Fatal("expected marshal error")
		}
	})
}
