package ripple

// ProductsSearchedPayload is the payload for products_searched.
type ProductsSearchedPayload struct {
	Query            string           `json:"query"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductListViewedPayload is the payload for product_list_viewed.
type ProductListViewedPayload struct {
	ListID           string           `json:"listId,omitempty"`
	Category         *Category        `json:"category,omitempty"`
	Pagination       *Pagination      `json:"pagination,omitempty"`
	Products         []Product        `json:"products"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductListFilteredPayload is the payload for product_list_filtered.
type ProductListFilteredPayload struct {
	ListID           string           `json:"listId,omitempty"`
	Category         *Category        `json:"category,omitempty"`
	Filters          []Filter         `json:"filters"`
	Sorts            []Sort           `json:"sorts"`
	Products         []Product        `json:"products"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CouponEnteredRemovedPayload is the payload for coupon entered/removed.
type CouponEnteredRemovedPayload struct {
	Coupon           Coupon           `json:"coupon"`
	Checkout         Checkout         `json:"checkout"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CouponDeniedPayload is the payload for coupon_denied.
type CouponDeniedPayload struct {
	Coupon           Coupon           `json:"coupon"`
	Checkout         Checkout         `json:"checkout"`
	Reason           string           `json:"reason"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// PromotionPayload is the payload for promotion events.
type PromotionPayload struct {
	PromotionID      string           `json:"promotionId"`
	PromotionTitle   string           `json:"promotionTitle,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// PaymentAuthorizedPayload is the payload for payment_authorized.
type PaymentAuthorizedPayload struct {
	Payment          Payment          `json:"payment"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// PaymentCapturedPayload is the payload for payment_captured.
type PaymentCapturedPayload struct {
	Payment          Payment          `json:"payment"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// PaymentFailedPayload is the payload for payment_failed.
type PaymentFailedPayload struct {
	Payment          Payment          `json:"payment"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// PaymentRefundedPayload is the payload for payment_refunded.
type PaymentRefundedPayload struct {
	Payment          Payment          `json:"payment"`
	Reason           string           `json:"reason,omitempty"`
	ReturnedAmount   Money            `json:"returnedAmount"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ReferralSharedPayload is the payload for referral_shared.
type ReferralSharedPayload struct {
	Referral         Referral         `json:"referral"`
	Medium           string           `json:"medium,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ReferralAppliedPayload is the payload for referral_applied.
type ReferralAppliedPayload struct {
	Referral         Referral         `json:"referral"`
	Flow             string           `json:"flow,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// IncentiveGrantedPayload is the payload for incentive_granted.
type IncentiveGrantedPayload struct {
	Incentive        Incentive        `json:"incentive"`
	SourceID         string           `json:"sourceId,omitempty"`
	SourceTitle      string           `json:"sourceTitle,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// IncentiveRedeemedPayload is the payload for incentive_redeemed.
type IncentiveRedeemedPayload struct {
	Incentive        Incentive        `json:"incentive"`
	RedeemerID       string           `json:"redeemerId,omitempty"`
	RedeemerTitle    string           `json:"redeemerTitle,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// IncentiveClaimedPayload is the payload for incentive_claimed.
type IncentiveClaimedPayload struct {
	Incentive        Incentive        `json:"incentive"`
	SourceID         string           `json:"sourceId,omitempty"`
	SourceTitle      string           `json:"sourceTitle,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// IncentiveExpiredPayload is the payload for incentive_expired.
type IncentiveExpiredPayload struct {
	Incentive        Incentive        `json:"incentive"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ChallengeStartedPayload is the payload for challenge_started.
type ChallengeStartedPayload struct {
	Challenge        Challenge        `json:"challenge"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ChallengeCompletedPayload is the payload for challenge_completed.
type ChallengeCompletedPayload struct {
	Challenge        Challenge        `json:"challenge"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ChallengeStepCompletedPayload is the payload for challenge_step_completed.
type ChallengeStepCompletedPayload struct {
	Challenge        Challenge        `json:"challenge"`
	Step             string           `json:"step"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}
