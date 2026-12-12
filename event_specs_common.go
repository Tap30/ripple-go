package ripple

// PredefinedSchemaVersion is the schema version attached to all predefined
// CDP events. Bump when predefined payload shapes change.
const PredefinedSchemaVersion = "1"

// CustomProperties holds additional custom fields.
type CustomProperties = map[string]any

// Money represents a monetary value.
type Money struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// Category represents a product category.
type Category struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
}

// GeoLocation represents geographical coordinates.
type GeoLocation struct {
	Lat  float64 `json:"lat"`
	Long float64 `json:"long"`
}

// Address represents a physical address.
type Address struct {
	FullAddress      string           `json:"fullAddress"`
	City             string           `json:"city"`
	Location         *GeoLocation     `json:"location,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Arrival describes an expected arrival window.
type Arrival struct {
	AbsoluteArriveAt *int64  `json:"absoluteArriveAt,omitempty"`
	RangeArriveAt    []int64 `json:"rangeArriveAt,omitempty"`
}

// Shipping describes shipping details.
type Shipping struct {
	Price            Money            `json:"price"`
	Method           string           `json:"method"`
	Origin           *Address         `json:"origin,omitempty"`
	Destination      Address          `json:"destination"`
	Arrival          *Arrival         `json:"arrival,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Coupon represents a discount coupon.
type Coupon struct {
	Code             string           `json:"code"`
	Amount           Money            `json:"amount"`
	ID               string           `json:"id,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Product represents a purchasable item.
type Product struct {
	ProductID        string           `json:"productId"`
	ProductTitle     string           `json:"productTitle,omitempty"`
	Category         *Category        `json:"category,omitempty"`
	SKUId            string           `json:"skuId,omitempty"`
	Vendor           string           `json:"vendor,omitempty"`
	Price            Money            `json:"price"`
	Discount         *Money           `json:"discount,omitempty"`
	Quantity         *int             `json:"quantity,omitempty"`
	Position         *int             `json:"position,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Reward represents an incentive reward value.
type Reward struct {
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit"`
}

// Incentive represents a reward such as loyalty points or cashback.
type Incentive struct {
	IncentiveID      string           `json:"incentiveId"`
	IncentiveTitle   string           `json:"incentiveTitle,omitempty"`
	Type             string           `json:"type"`
	Reward           Reward           `json:"reward"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Order represents a finalized or processing order.
type Order struct {
	OrderID          string           `json:"orderId"`
	CheckoutID       string           `json:"checkoutId,omitempty"`
	TransactionID    string           `json:"transactionId,omitempty"`
	CartID           string           `json:"cartId,omitempty"`
	TotalValue       Money            `json:"totalValue"`
	TotalDiscount    *Money           `json:"totalDiscount,omitempty"`
	SubtotalValue    *Money           `json:"subtotalValue,omitempty"`
	Tax              *Money           `json:"tax,omitempty"`
	Shipping         *Shipping        `json:"shipping,omitempty"`
	PaymentMethod    string           `json:"paymentMethod,omitempty"`
	Incentives       []Incentive      `json:"incentives,omitempty"`
	Products         []Product        `json:"products"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// CheckoutOrder is the in-progress order inside a checkout session.
type CheckoutOrder struct {
	CartID           string           `json:"cartId,omitempty"`
	TotalValue       Money            `json:"totalValue"`
	TotalDiscount    *Money           `json:"totalDiscount,omitempty"`
	SubtotalValue    *Money           `json:"subtotalValue,omitempty"`
	Tax              *Money           `json:"tax,omitempty"`
	Shipping         *Shipping        `json:"shipping,omitempty"`
	PaymentMethod    string           `json:"paymentMethod,omitempty"`
	Incentives       []Incentive      `json:"incentives,omitempty"`
	Products         []Product        `json:"products"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Checkout represents an active checkout session.
type Checkout struct {
	CheckoutID       string           `json:"checkoutId,omitempty"`
	Order            CheckoutOrder    `json:"order"`
	Step             string           `json:"step"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Pagination describes list pagination.
type Pagination struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// Filter is a key-value filter applied to a list.
type Filter struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Sort is a sorting parameter applied to a list.
type Sort struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Payment represents a payment transaction.
type Payment struct {
	PaymentID        string           `json:"paymentId"`
	Gateway          string           `json:"gateway,omitempty"`
	Method           string           `json:"method"`
	Value            Money            `json:"value"`
	Order            *Order           `json:"order,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Campaign represents marketing campaign parameters.
type Campaign struct {
	Source  string `json:"source"`
	Medium  string `json:"medium"`
	Name    string `json:"name,omitempty"`
	Term    string `json:"term,omitempty"`
	Content string `json:"content,omitempty"`
}

// Cart represents a shopping cart.
type Cart struct {
	CartID           string           `json:"cartId,omitempty"`
	Products         []Product        `json:"products"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Challenge represents a gamification challenge.
type Challenge struct {
	ChallengeID      string           `json:"challengeId"`
	ChallengeTitle   string           `json:"challengeTitle,omitempty"`
	Category         *Category        `json:"category,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// Referral represents a referral.
type Referral struct {
	ReferralCode     string           `json:"referralCode"`
	ReferrerID       string           `json:"referrerId,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// AppState is an application lifecycle state.
type AppState string

// Application states.
const (
	AppStateOpened     AppState = "opened"
	AppStateClosed     AppState = "closed"
	AppStateForeground AppState = "foreground"
	AppStateBackground AppState = "background"
)

// UserTraits contains user profile attributes.
type UserTraits struct {
	FirstName        string           `json:"firstName,omitempty"`
	LastName         string           `json:"lastName,omitempty"`
	FullName         string           `json:"fullName,omitempty"`
	Username         string           `json:"username,omitempty"`
	Age              *int             `json:"age,omitempty"`
	Email            string           `json:"email,omitempty"`
	Phone            string           `json:"phone,omitempty"`
	Gender           string           `json:"gender,omitempty"`
	Birthday         *int64           `json:"birthday,omitempty"`
	RegisteredAt     *int64           `json:"registeredAt,omitempty"`
	Address          *Address         `json:"address,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// UserIdentifiedPayload is the payload for the user_identified event.
type UserIdentifiedPayload struct {
	UserID string     `json:"userId"`
	Traits UserTraits `json:"traits"`
}

// ScreenPayload is the payload for the screened event.
type ScreenPayload struct {
	Title            string           `json:"title"`
	URL              string           `json:"url"`
	Pathname         string           `json:"pathname,omitempty"`
	Referrer         string           `json:"referrer,omitempty"`
	Search           string           `json:"search,omitempty"`
	Keywords         []string         `json:"keywords,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// AppStateChangedPayload is the payload for app_state_changed.
type AppStateChangedPayload struct {
	NewState      AppState  `json:"newState"`
	PreviousState *AppState `json:"previousState,omitempty"`
}

// ClickedPayload is the payload for the clicked event.
type ClickedPayload struct {
	ElementID        string           `json:"elementId"`
	ElementType      string           `json:"elementType,omitempty"`
	ElementTitle     string           `json:"elementTitle,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}

// ViewedPayload is the payload for the viewed event.
type ViewedPayload struct {
	ElementID        string           `json:"elementId"`
	ElementType      string           `json:"elementType,omitempty"`
	ElementTitle     string           `json:"elementTitle,omitempty"`
	Campaign         *Campaign        `json:"campaign,omitempty"`
	CustomProperties CustomProperties `json:"customProperties,omitempty"`
}
