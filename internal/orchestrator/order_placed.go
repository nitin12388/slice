package orchestrator

import (
	"context"
	"log"

	"slice/internal/client"
	"slice/internal/events"
	"slice/internal/models"
)

// OrderPlacedOrchestrator handles order.placed events.
// Responsibilities:
// - Hard allocate inventory
// - Notify user of successful order placement
// - Transition order to CONFIRMED state
// - Publish order.confirmed event
type OrderPlacedOrchestrator struct {
	BaseOrchestrator
	inventoryClient client.InventoryClient
}

// NewOrderPlacedOrchestrator creates a new OrderPlacedOrchestrator.
func NewOrderPlacedOrchestrator(
	inventoryClient client.InventoryClient,
	orderService OrderStateTransitioner,
	eventDispatcher EventPublisher,
) *OrderPlacedOrchestrator {
	return &OrderPlacedOrchestrator{
		BaseOrchestrator: NewBaseOrchestrator(events.EventTypeOrderPlaced, orderService, eventDispatcher),
		inventoryClient:  inventoryClient,
	}
}

// Handle processes the order.placed event.
func (o *OrderPlacedOrchestrator) Handle(ctx context.Context, event *events.OrderEvent) error {
	log.Printf("[OrderPlacedOrchestrator] Handling event %s for order %s", event.EventID, event.OrderID)

	// Step 1: Hard allocate inventory (convert soft allocation to hard)
	if err := o.inventoryClient.HardAllocateInventory(ctx, event.OrderID); err != nil {
		log.Printf("[OrderPlacedOrchestrator] Failed to hard allocate inventory: %v", err)
		return err
	}
	log.Printf("[OrderPlacedOrchestrator] Inventory hard allocated for order %s", event.OrderID)

	// Step 2: Send notification to user (TODO: implement notification service)
	log.Printf("[OrderPlacedOrchestrator] Sending order confirmation to user %s", event.UserID)

	// Step 3: Transition to CONFIRMED and publish next event
	if err := o.transitionAndPublish(ctx, event.OrderID, models.OrderStatePlaced, models.OrderStateConfirmed); err != nil {
		log.Printf("[OrderPlacedOrchestrator] Failed to transition to CONFIRMED: %v", err)
		return err
	}
	log.Printf("[OrderPlacedOrchestrator] Order %s transitioned to CONFIRMED, event published", event.OrderID)

	return nil
}
