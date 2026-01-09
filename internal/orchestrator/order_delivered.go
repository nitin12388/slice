package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
)

// OrderDeliveredOrchestrator handles order.delivered events.
// Responsibilities:
// - Send delivery confirmation
// - Request feedback/review
// - Update loyalty points
// This is a terminal state - no further transitions
type OrderDeliveredOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: notificationService, loyaltyService, reviewService
}

// NewOrderDeliveredOrchestrator creates a new OrderDeliveredOrchestrator.
func NewOrderDeliveredOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderDeliveredOrchestrator {
	return &OrderDeliveredOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderDelivered, orderService, eventDispatcher),
	}
}

// Handle processes the order.delivered event.
func (o *OrderDeliveredOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderDeliveredOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Send delivery confirmation
	log.Printf("[OrderDeliveredOrchestrator] Sending delivery confirmation to user %s", event.UserID)

	// Step 2: Request feedback
	log.Printf("[OrderDeliveredOrchestrator] Scheduling feedback request for order %s", event.OrderID)

	// Step 3: Update loyalty points
	log.Printf("[OrderDeliveredOrchestrator] Updating loyalty points for user %s", event.UserID)

	// Terminal state - no further transitions
	log.Printf("[OrderDeliveredOrchestrator] Order %s completed successfully", event.OrderID)

	return nil
}
