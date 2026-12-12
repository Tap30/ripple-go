package ripple

// OrderCompletedPayload is the payload for order_completed.
type OrderCompletedPayload struct {
	Order            Order            `json:"order"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderFailedPayload is the payload for order_failed.
type OrderFailedPayload struct {
	Order            Order            `json:"order"`
	Reason           string           `json:"reason"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderCancelledPayload is the payload for order_cancelled.
type OrderCancelledPayload struct {
	Order            Order            `json:"order"`
	Issuer           string           `json:"issuer,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderShippedPayload is the payload for order_shipped.
type OrderShippedPayload struct {
	Order            Order            `json:"order"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderProductFulfilledPayload is the payload for order_product_fulfilled.
type OrderProductFulfilledPayload struct {
	Order            Order            `json:"order"`
	Product          Product          `json:"product"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderRefundedPayload is the payload for order_refunded.
type OrderRefundedPayload struct {
	Order            Order            `json:"order"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderProductReturnedPayload is the payload for order_product_returned.
type OrderProductReturnedPayload struct {
	Order              Order            `json:"order"`
	Product            Product          `json:"product"`
	Reason             string           `json:"reason"`
	RefundMethod       string           `json:"refundMethod,omitempty"`
	TotalReturnedValue Money            `json:"totalReturnedValue"`
	CustomProperties   CustomProperties `json:"customProperties,omitempty"`
}

// OrderUpdatedPayload is the payload for order_updated.
type OrderUpdatedPayload struct {
	Order            Order            `json:"order"`
	Reason           string           `json:"reason,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderFulfillmentStatusUpdatedPayload is the payload for
// order_fulfillment_status_updated.
type OrderFulfillmentStatusUpdatedPayload struct {
	Order            Order            `json:"order"`
	PreviousStatus   string           `json:"previousStatus,omitempty"`
	NewStatus        string           `json:"newStatus"`
	Reason           string           `json:"reason,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// OrderReviewedPayload is the payload for order_reviewed.
type OrderReviewedPayload struct {
	Order            Order            `json:"order"`
	ReviewID         string           `json:"reviewId"`
	Rating           float64          `json:"rating"`
	Title            string           `json:"title,omitempty"`
	Body             string           `json:"body,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}
