package orchestrator

import (
	"context"
	"log"

	"slice/internal/events"
	"slice/internal/models"
)

// OrderShippedOrchestrator handles order.shipped events.
// Responsibilities:
// - Send shipping notification with tracking info
// - Update delivery estimates
// - Transition order to DELIVERED state
// - Publish order.delivered event
type OrderShippedOrchestrator struct {
	BaseOrchestrator
	// Add dependencies: shippingClient, notificationService
}

// NewOrderShippedOrchestrator creates a new OrderShippedOrchestrator.
func NewOrderShippedOrchestrator(
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderShippedOrchestrator {
	return &OrderShippedOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderShipped, orderService, eventDispatcher),
	}
}

// Handle processes the order.shipped event.
func (o *OrderShippedOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderShippedOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Get tracking information
	trackingNumber := event.Metadata["tracking_number"]
	log.Printf("[OrderShippedOrchestrator] Order %s shipped with tracking: %v", event.OrderID, trackingNumber)

	// Step 2: Send shipping notification to user
	log.Printf("[OrderShippedOrchestrator] Sending shipping notification to user %s", event.UserID)

	// Step 3: Update delivery partner
	log.Printf("[OrderShippedOrchestrator] Notifying delivery partner for order %s", event.OrderID)

	// Step 4: Transition to DELIVERED and publish next event
	if err := o.transitionAndPublish(ctx, event.OrderID, models.OrderStateShipped, models.OrderStateDelivered); err != nil {
		log.Printf("[OrderShippedOrchestrator] Failed to transition to DELIVERED: %v", err)
		return err
	}
	log.Printf("[OrderShippedOrchestrator] Order %s transitioned to DELIVERED, event published", event.OrderID)

	return nil
}
