package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
	"slice/internal/models"
)

// OrderConfirmedOrchestrator handles order.confirmed events.
// Responsibilities:
// - Notify warehouse to start picking
// - Update analytics
// - Transition order to PROCESSING state
// - Publish order.processing event
type OrderConfirmedOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: warehouseClient, analyticsService, notificationService
}

// NewOrderConfirmedOrchestrator creates a new OrderConfirmedOrchestrator.
func NewOrderConfirmedOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderConfirmedOrchestrator {
	return &OrderConfirmedOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderConfirmed, orderService, eventDispatcher),
	}
}

// Handle processes the order.confirmed event.
func (o *OrderConfirmedOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderConfirmedOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Notify warehouse to start picking
	log.Printf("[OrderConfirmedOrchestrator] Notifying warehouse for order %s", event.OrderID)

	// Step 2: Update analytics
	log.Printf("[OrderConfirmedOrchestrator] Recording analytics for order %s", event.OrderID)

	// Step 3: Send notification to user
	log.Printf("[OrderConfirmedOrchestrator] Sending confirmation to user %s", event.UserID)

	// Step 4: Transition to PROCESSING and publish next event
	if err := o.transitionAndPublish(ctx, event.OrderID, models.OrderStateConfirmed, models.OrderStateProcessing); err != nil {
		log.Printf("[OrderConfirmedOrchestrator] Failed to transition to PROCESSING: %v", err)
		return err
	}
	log.Printf("[OrderConfirmedOrchestrator] Order %s transitioned to PROCESSING, event published", event.OrderID)

	return nil
}
