package ripple

// PredefinedEventNames lists every predefined CDP event name.
var PredefinedEventNames = []string{
	"user_identified",
	"screened",
	"app_state_changed",
	"clicked",
	"viewed",
	"product_clicked",
	"product_viewed",
	"product_shared",
	"products_searched",
	"product_list_viewed",
	"product_list_filtered",
	"product_reviewed",
	"product_added_to_wishlist",
	"product_removed_from_wishlist",
	"product_added_to_cart",
	"product_removed_from_cart",
	"cart_viewed",
	"cart_emptied",
	"checkout_started",
	"checkout_step_viewed",
	"checkout_step_completed",
	"order_completed",
	"order_failed",
	"order_cancelled",
	"order_shipped",
	"order_refunded",
	"order_updated",
	"order_product_fulfilled",
	"order_product_returned",
	"order_fulfillment_status_updated",
	"order_reviewed",
	"coupon_entered",
	"coupon_removed",
	"coupon_denied",
	"promotion_viewed",
	"promotion_clicked",
	"payment_authorized",
	"payment_captured",
	"payment_failed",
	"payment_refunded",
	"referral_shared",
	"referral_applied",
	"incentive_granted",
	"incentive_redeemed",
	"incentive_claimed",
	"incentive_expired",
	"challenge_started",
	"challenge_completed",
	"challenge_step_completed",
}

var predefinedEventNameSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(PredefinedEventNames))
	for _, name := range PredefinedEventNames {
		set[name] = struct{}{}
	}
	return set
}()

// IsPredefinedEvent reports whether name is a predefined CDP event name.
func IsPredefinedEvent(name string) bool {
	_, ok := predefinedEventNameSet[name]
	return ok
}
