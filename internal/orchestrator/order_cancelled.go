package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
)

// OrderCancelledOrchestrator handles order.cancelled events.
// Responsibilities:
// - Release inventory allocation
// - Process refund
// - Send cancellation notification
// This is a terminal state - no further transitions
type OrderCancelledOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: inventoryClient, paymentClient, notificationService
}

// NewOrderCancelledOrchestrator creates a new OrderCancelledOrchestrator.
func NewOrderCancelledOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderCancelledOrchestrator {
	return &OrderCancelledOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderCancelled, orderService, eventDispatcher),
	}
}

// Handle processes the order.cancelled event.
func (o *OrderCancelledOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderCancelledOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Release inventory allocation
	log.Printf("[OrderCancelledOrchestrator] Releasing inventory for order %s", event.OrderID)

	// Step 2: Process refund if payment was made
	if event.OldState != "" && event.OldState != "DRAFT" {
		log.Printf("[OrderCancelledOrchestrator] Processing refund for order %s", event.OrderID)
	}

	// Step 3: Send cancellation notification
	log.Printf("[OrderCancelledOrchestrator] Sending cancellation notification to user %s", event.UserID)

	// Terminal state - no further transitions
	log.Printf("[OrderCancelledOrchestrator] Order %s cancelled successfully", event.OrderID)

	return nil
}
