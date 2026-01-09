package events

import (
	"time"

	"github.com/google/uuid"

	"slice/internal/models"
)

// EventType represents the type of order event.
type EventType string

const (
	EventTypeOrderPlaced     EventType = "order.placed"
	EventTypeOrderConfirmed  EventType = "order.confirmed"
	EventTypeOrderProcessing EventType = "order.processing"
	EventTypeOrderShipped    EventType = "order.shipped"
	EventTypeOrderDelivered  EventType = "order.delivered"
	EventTypeOrderReturned   EventType = "order.returned"
	EventTypeOrderCancelled  EventType = "order.cancelled"
)

// EventTypeFromState converts an OrderState to its corresponding EventType.
func EventTypeFromState(state models.OrderState) EventType {
	switch state {
	case models.OrderStatePlaced:
		return EventTypeOrderPlaced
	case models.OrderStateConfirmed:
		return EventTypeOrderConfirmed
	case models.OrderStateProcessing:
		return EventTypeOrderProcessing
	case models.OrderStateShipped:
		return EventTypeOrderShipped
	case models.OrderStateDelivered:
		return EventTypeOrderDelivered
	case models.OrderStateReturned:
		return EventTypeOrderReturned
	case models.OrderStateCancelled:
		return EventTypeOrderCancelled
	default:
		return ""
	}
}

// NewEventID generates a new unique event ID.
func NewEventID() string {
	return uuid.New().String()
}

// OrderEvent represents an event that occurs during order lifecycle.
type OrderEvent struct {
	EventID   string            `json:"event_id"`
	EventType EventType         `json:"event_type"`
	OrderID   string            `json:"order_id"`
	UserID    string            `json:"user_id"`
	OldState  models.OrderState `json:"old_state,omitempty"`
	NewState  models.OrderState `json:"new_state"`
	Timestamp time.Time         `json:"timestamp"`
	Metadata  map[string]any    `json:"metadata,omitempty"`
}

// NewOrderEvent creates a new OrderEvent.
func NewOrderEvent(eventID string, order *models.Order, oldState, newState models.OrderState) *OrderEvent {
	return &OrderEvent{
		EventID:   eventID,
		EventType: EventTypeFromState(newState),
		OrderID:   order.ID,
		UserID:    order.UserID,
		OldState:  oldState,
		NewState:  newState,
		Timestamp: time.Now().UTC(),
		Metadata:  make(map[string]any),
	}
}

// WithMetadata adds metadata to the event.
func (e *OrderEvent) WithMetadata(key string, value any) *OrderEvent {
	if e.Metadata == nil {
		e.Metadata = make(map[string]any)
	}
	e.Metadata[key] = value
	return e
}
