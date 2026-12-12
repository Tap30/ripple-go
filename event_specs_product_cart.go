package ripple

// ProductClickedPayload is the payload for product_clicked.
type ProductClickedPayload struct {
	Product          Product          `json:"product"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductViewedPayload is the payload for product_viewed.
type ProductViewedPayload struct {
	Product          Product          `json:"product"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductSharedPayload is the payload for product_shared.
type ProductSharedPayload struct {
	SharingMethod    string           `json:"sharingMethod,omitempty"`
	Message          string           `json:"message,omitempty"`
	Recipient        string           `json:"recipient,omitempty"`
	Product          Product          `json:"product"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductWishlistPayload is the payload for wishlist add/remove events.
type ProductWishlistPayload struct {
	WishlistID       string           `json:"wishlistId,omitempty"`
	Referrer         string           `json:"referrer,omitempty"`
	Product          Product          `json:"product"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CartModificationPayload is the payload for cart add/remove events.
type CartModificationPayload struct {
	Cart             Cart             `json:"cart"`
	Referrer         string           `json:"referrer,omitempty"`
	Product          Product          `json:"product"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ProductReviewedPayload is the payload for product_reviewed.
type ProductReviewedPayload struct {
	Product          Product          `json:"product"`
	ReviewID         string           `json:"reviewId"`
	Rating           float64          `json:"rating"`
	Title            string           `json:"title,omitempty"`
	Body             string           `json:"body,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CartViewedPayload is the payload for cart_viewed.
type CartViewedPayload struct {
	Cart             Cart             `json:"cart"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CartEmptiedPayload is the payload for cart_emptied.
type CartEmptiedPayload struct {
	Cart             Cart             `json:"cart"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CheckoutStartedPayload is the payload for checkout_started.
type CheckoutStartedPayload struct {
	Checkout         Checkout         `json:"checkout"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CheckoutStepPayload is the payload for checkout step events.
type CheckoutStepPayload struct {
	Checkout         Checkout         `json:"checkout"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}
