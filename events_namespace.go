package ripple

// EventsNamespace provides typed methods for predefined CDP events.
// Every method attaches PredefinedSchemaVersion.
type EventsNamespace struct {
	client *Client
	logger LoggerAdapter
}

// AppStateChanged tracks app_state_changed.
func (n *EventsNamespace) AppStateChanged(payload AppStateChangedPayload) error {
	if payload.NewState == AppStateBackground || payload.NewState == AppStateForeground {
		n.logger.Warn("AppState \"" + string(payload.NewState) + "\" is deprecated. Use \"opened\" or \"closed\" instead.")
	}
	return n.track("app_state_changed", payload)
}

// ProductClicked tracks product_clicked.
func (n *EventsNamespace) ProductClicked(payload ProductClickedPayload) error {
	return n.track("product_clicked", payload)
}

// ProductViewed tracks product_viewed.
func (n *EventsNamespace) ProductViewed(payload ProductViewedPayload) error {
	return n.track("product_viewed", payload)
}

// ProductShared tracks product_shared.
func (n *EventsNamespace) ProductShared(payload ProductSharedPayload) error {
	return n.track("product_shared", payload)
}

// ProductsSearched tracks products_searched.
func (n *EventsNamespace) ProductsSearched(payload ProductsSearchedPayload) error {
	return n.track("products_searched", payload)
}

// ProductListViewed tracks product_list_viewed.
func (n *EventsNamespace) ProductListViewed(payload ProductListViewedPayload) error {
	return n.track("product_list_viewed", payload)
}

// ProductListFiltered tracks product_list_filtered.
func (n *EventsNamespace) ProductListFiltered(payload ProductListFilteredPayload) error {
	return n.track("product_list_filtered", payload)
}

// ProductReviewed tracks product_reviewed.
func (n *EventsNamespace) ProductReviewed(payload ProductReviewedPayload) error {
	return n.track("product_reviewed", payload)
}

// ProductAddedToWishlist tracks product_added_to_wishlist.
func (n *EventsNamespace) ProductAddedToWishlist(payload ProductWishlistPayload) error {
	return n.track("product_added_to_wishlist", payload)
}

// ProductRemovedFromWishlist tracks product_removed_from_wishlist.
func (n *EventsNamespace) ProductRemovedFromWishlist(payload ProductWishlistPayload) error {
	return n.track("product_removed_from_wishlist", payload)
}

// ProductAddedToCart tracks product_added_to_cart.
func (n *EventsNamespace) ProductAddedToCart(payload CartModificationPayload) error {
	return n.track("product_added_to_cart", payload)
}

// ProductRemovedFromCart tracks product_removed_from_cart.
func (n *EventsNamespace) ProductRemovedFromCart(payload CartModificationPayload) error {
	return n.track("product_removed_from_cart", payload)
}

// CartViewed tracks cart_viewed.
func (n *EventsNamespace) CartViewed(payload CartViewedPayload) error {
	return n.track("cart_viewed", payload)
}

// CartEmptied tracks cart_emptied.
func (n *EventsNamespace) CartEmptied(payload CartEmptiedPayload) error {
	return n.track("cart_emptied", payload)
}

// CheckoutStarted tracks checkout_started.
func (n *EventsNamespace) CheckoutStarted(payload CheckoutStartedPayload) error {
	return n.track("checkout_started", payload)
}

// CheckoutStepViewed tracks checkout_step_viewed.
func (n *EventsNamespace) CheckoutStepViewed(payload CheckoutStepPayload) error {
	return n.track("checkout_step_viewed", payload)
}

// CheckoutStepCompleted tracks checkout_step_completed.
func (n *EventsNamespace) CheckoutStepCompleted(payload CheckoutStepPayload) error {
	return n.track("checkout_step_completed", payload)
}

// OrderCompleted tracks order_completed.
func (n *EventsNamespace) OrderCompleted(payload OrderCompletedPayload) error {
	return n.track("order_completed", payload)
}

// OrderFailed tracks order_failed.
func (n *EventsNamespace) OrderFailed(payload OrderFailedPayload) error {
	return n.track("order_failed", payload)
}

// OrderCancelled tracks order_cancelled.
func (n *EventsNamespace) OrderCancelled(payload OrderCancelledPayload) error {
	return n.track("order_cancelled", payload)
}

// OrderShipped tracks order_shipped.
func (n *EventsNamespace) OrderShipped(payload OrderShippedPayload) error {
	return n.track("order_shipped", payload)
}

// OrderRefunded tracks order_refunded.
func (n *EventsNamespace) OrderRefunded(payload OrderRefundedPayload) error {
	return n.track("order_refunded", payload)
}

// OrderUpdated tracks order_updated.
func (n *EventsNamespace) OrderUpdated(payload OrderUpdatedPayload) error {
	return n.track("order_updated", payload)
}

// OrderProductFulfilled tracks order_product_fulfilled.
func (n *EventsNamespace) OrderProductFulfilled(payload OrderProductFulfilledPayload) error {
	return n.track("order_product_fulfilled", payload)
}

// OrderProductReturned tracks order_product_returned.
func (n *EventsNamespace) OrderProductReturned(payload OrderProductReturnedPayload) error {
	return n.track("order_product_returned", payload)
}

// OrderFulfillmentStatusUpdated tracks order_fulfillment_status_updated.
func (n *EventsNamespace) OrderFulfillmentStatusUpdated(payload OrderFulfillmentStatusUpdatedPayload) error {
	return n.track("order_fulfillment_status_updated", payload)
}

// OrderReviewed tracks order_reviewed.
func (n *EventsNamespace) OrderReviewed(payload OrderReviewedPayload) error {
	return n.track("order_reviewed", payload)
}

// CouponEntered tracks coupon_entered.
func (n *EventsNamespace) CouponEntered(payload CouponEnteredRemovedPayload) error {
	return n.track("coupon_entered", payload)
}

// CouponRemoved tracks coupon_removed.
func (n *EventsNamespace) CouponRemoved(payload CouponEnteredRemovedPayload) error {
	return n.track("coupon_removed", payload)
}

// CouponDenied tracks coupon_denied.
func (n *EventsNamespace) CouponDenied(payload CouponDeniedPayload) error {
	return n.track("coupon_denied", payload)
}

// PromotionViewed tracks promotion_viewed.
func (n *EventsNamespace) PromotionViewed(payload PromotionPayload) error {
	return n.track("promotion_viewed", payload)
}

// PromotionClicked tracks promotion_clicked.
func (n *EventsNamespace) PromotionClicked(payload PromotionPayload) error {
	return n.track("promotion_clicked", payload)
}

// PaymentAuthorized tracks payment_authorized.
func (n *EventsNamespace) PaymentAuthorized(payload PaymentAuthorizedPayload) error {
	return n.track("payment_authorized", payload)
}

// PaymentCaptured tracks payment_captured.
func (n *EventsNamespace) PaymentCaptured(payload PaymentCapturedPayload) error {
	return n.track("payment_captured", payload)
}

// PaymentFailed tracks payment_failed.
func (n *EventsNamespace) PaymentFailed(payload PaymentFailedPayload) error {
	return n.track("payment_failed", payload)
}

// PaymentRefunded tracks payment_refunded.
func (n *EventsNamespace) PaymentRefunded(payload PaymentRefundedPayload) error {
	return n.track("payment_refunded", payload)
}

// ReferralShared tracks referral_shared.
func (n *EventsNamespace) ReferralShared(payload ReferralSharedPayload) error {
	return n.track("referral_shared", payload)
}

// ReferralApplied tracks referral_applied.
func (n *EventsNamespace) ReferralApplied(payload ReferralAppliedPayload) error {
	return n.track("referral_applied", payload)
}

// IncentiveGranted tracks incentive_granted.
func (n *EventsNamespace) IncentiveGranted(payload IncentiveGrantedPayload) error {
	return n.track("incentive_granted", payload)
}

// IncentiveRedeemed tracks incentive_redeemed.
func (n *EventsNamespace) IncentiveRedeemed(payload IncentiveRedeemedPayload) error {
	return n.track("incentive_redeemed", payload)
}

// IncentiveClaimed tracks incentive_claimed.
func (n *EventsNamespace) IncentiveClaimed(payload IncentiveClaimedPayload) error {
	return n.track("incentive_claimed", payload)
}

// IncentiveExpired tracks incentive_expired.
func (n *EventsNamespace) IncentiveExpired(payload IncentiveExpiredPayload) error {
	return n.track("incentive_expired", payload)
}

// ChallengeStarted tracks challenge_started.
func (n *EventsNamespace) ChallengeStarted(payload ChallengeStartedPayload) error {
	return n.track("challenge_started", payload)
}

// ChallengeCompleted tracks challenge_completed.
func (n *EventsNamespace) ChallengeCompleted(payload ChallengeCompletedPayload) error {
	return n.track("challenge_completed", payload)
}

// ChallengeStepCompleted tracks challenge_step_completed.
func (n *EventsNamespace) ChallengeStepCompleted(payload ChallengeStepCompletedPayload) error {
	return n.track("challenge_step_completed", payload)
}

func (n *EventsNamespace) track(name string, payload any) error {
	mapped, err := toPayloadMap(payload)
	if err != nil {
		n.logger.Error("Failed to marshal event payload")
		return err
	}
	return n.client.Track(name, mapped, WithSchemaVersion(PredefinedSchemaVersion))
}
