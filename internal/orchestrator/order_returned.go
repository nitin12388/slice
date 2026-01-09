package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
)

// OrderReturnedOrchestrator handles order.returned events.
// Responsibilities:
// - Process return and refund
// - Update inventory
// - Send return confirmation
// This is a terminal state - no further transitions
type OrderReturnedOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: inventoryClient, paymentClient, notificationService
}

// NewOrderReturnedOrchestrator creates a new OrderReturnedOrchestrator.
func NewOrderReturnedOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderReturnedOrchestrator {
	return &OrderReturnedOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderReturned, orderService, eventDispatcher),
	}
}

// Handle processes the order.returned event.
func (o *OrderReturnedOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderReturnedOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Update inventory (return items to stock)
	log.Printf("[OrderReturnedOrchestrator] Returning items to inventory for order %s", event.OrderID)

	// Step 2: Process refund
	log.Printf("[OrderReturnedOrchestrator] Processing refund for order %s", event.OrderID)

	// Step 3: Send return confirmation
	log.Printf("[OrderReturnedOrchestrator] Sending return confirmation to user %s", event.UserID)

	// Terminal state - no further transitions
	log.Printf("[OrderReturnedOrchestrator] Order %s return processed successfully", event.OrderID)

	return nil
}
