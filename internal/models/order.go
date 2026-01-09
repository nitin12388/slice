package models

import "time"

// OrderState represents the state of an order in its lifecycle.
type OrderState string

const (
	OrderStateDraft      OrderState = "DRAFT"
	OrderStatePlaced     OrderState = "PLACED"     // After payment
	OrderStateConfirmed  OrderState = "CONFIRMED"  // After 100% inventory check
	OrderStateProcessing OrderState = "PROCESSING" // Started packing
	OrderStateShipped    OrderState = "SHIPPED"
	OrderStateDelivered  OrderState = "DELIVERED"
	OrderStateReturned   OrderState = "RETURNED"
	OrderStateCancelled  OrderState = "CANCELLED"
)

// ValidOrderStates contains all valid order states.
var ValidOrderStates = []OrderState{
	OrderStateDraft,
	OrderStatePlaced,
	OrderStateConfirmed,
	OrderStateProcessing,
	OrderStateShipped,
	OrderStateDelivered,
	OrderStateReturned,
	OrderStateCancelled,
}

// allowedTransitions defines valid state transitions.
// Key is the current state, value is a list of allowed next states.
var allowedTransitions = map[OrderState][]OrderState{
	OrderStateDraft:      {OrderStatePlaced, OrderStateCancelled},
	OrderStatePlaced:     {OrderStateConfirmed, OrderStateCancelled},
	OrderStateConfirmed:  {OrderStateProcessing, OrderStateCancelled},
	OrderStateProcessing: {OrderStateShipped, OrderStateCancelled},
	OrderStateShipped:    {OrderStateDelivered, OrderStateReturned},
	OrderStateDelivered:  {OrderStateReturned},
	OrderStateReturned:   {}, // Terminal state
	OrderStateCancelled:  {}, // Terminal state
}

// IsValid checks if the order state is valid.
func (s OrderState) IsValid() bool {
	for _, valid := range ValidOrderStates {
		if s == valid {
			return true
		}
	}
	return false
}

// CanTransitionTo checks if the current state can transition to the target state.
func (s OrderState) CanTransitionTo(target OrderState) bool {
	allowed, exists := allowedTransitions[s]
	if !exists {
		return false
	}
	for _, state := range allowed {
		if state == target {
			return true
		}
	}
	return false
}

// Order represents a customer order.
type Order struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	PaymentID     string     `json:"payment_id"`
	Amount        float64    `json:"amount"`
	AddressID     string     `json:"address_id"`
	State         OrderState `json:"state"`
	Type          OrderType  `json:"type"`
	ParentOrderID string     `json:"parent_order_id,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// OrderProduct represents a product line item in an order.
type OrderProduct struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	ProductID string    `json:"product_id"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// OrderInstruction represents special instructions for an order.
type OrderInstruction struct {
	ID           string    `json:"id"`
	OrderID      string    `json:"order_id"`
	Instructions string    `json:"instructions"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PaymentStatus represents the status of a payment.
type PaymentStatus string

const (
	PaymentStatusSuccess PaymentStatus = "SUCCESS"
	PaymentStatusFailed  PaymentStatus = "FAILED"
	PaymentStatusPending PaymentStatus = "PENDING"
)

// OrderType represents the type of an order.
type OrderType string

const (
	OrderTypeDelivery OrderType = "DELIVERY"
	OrderTypeReturn   OrderType = "RETURN"
)

// ValidOrderTypes contains all valid order types.
var ValidOrderTypes = []OrderType{
	OrderTypeDelivery,
	OrderTypeReturn,
}

// IsValid checks if the order type is valid.
func (t OrderType) IsValid() bool {
	for _, valid := range ValidOrderTypes {
		if t == valid {
			return true
		}
	}
	return false
}
