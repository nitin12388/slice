package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
	"slice/internal/models"
)

// OrderProcessingOrchestrator handles order.processing events.
// Responsibilities:
// - Notify user that order is being packed
// - Update warehouse management system
// - Transition order to SHIPPED state
// - Publish order.shipped event
type OrderProcessingOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: warehouseClient, notificationService
}

// NewOrderProcessingOrchestrator creates a new OrderProcessingOrchestrator.
func NewOrderProcessingOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderProcessingOrchestrator {
	return &OrderProcessingOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderProcessing, orderService, eventDispatcher),
	}
}

// Handle processes the order.processing event.
func (o *OrderProcessingOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderProcessingOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Update warehouse management system
	log.Printf("[OrderProcessingOrchestrator] Updating WMS for order %s", event.OrderID)

	// Step 2: Send processing notification to user
	log.Printf("[OrderProcessingOrchestrator] Sending 'order being packed' notification to user %s", event.UserID)

	// Step 3: Calculate estimated delivery
	log.Printf("[OrderProcessingOrchestrator] Calculating delivery estimate for order %s", event.OrderID)

	// Step 4: Transition to SHIPPED and publish next event
	if err := o.transitionAndPublish(ctx, event.OrderID, models.OrderStateProcessing, models.OrderStateShipped); err != nil {
		log.Printf("[OrderProcessingOrchestrator] Failed to transition to SHIPPED: %v", err)
		return err
	}
	log.Printf("[OrderProcessingOrchestrator] Order %s transitioned to SHIPPED, event published", event.OrderID)

	return nil
}
