package orchestrator

import (
	"context"

	"slice/internal/events"
	"slice/internal/models"
)

// OrderStateTransitioner defines the interface for transitioning order states.
type OrderStateTransitioner interface {
	TransitionOrderStateSilent(ctx context.Context, orderID string, targetState models.OrderState) (*models.Order, error)
	GetOrderByID(ctx context.Context, id string) (*models.Order, error)
}

// EventPublisher defines the interface for publishing events.
type EventPublisher interface {
	Dispatch(event *events.OrderEvent)
}

// Orchestrator defines the strategy interface for handling order events.
// Each concrete orchestrator handles a specific event type.
type Orchestrator interface {
	// Handle processes the order event and performs necessary actions.
	// It may transition the order to the next state and publish the next event.
	Handle(ctx context.Context, event *events.OrderEvent) error

	// EventType returns the event type this orchestrator handles.
	EventType() events.EventType
}

// BaseOrchestrator provides common functionality for all orchestrators.
type BaseOrchestrator struct {
	eventType       events.EventType
	orderService    OrderStateTransitioner
	eventDispatcher EventPublisher
}

// NewBaseOrchestrator creates a new base orchestrator.
func NewBaseOrchestrator(eventType events.EventType, orderService OrderStateTransitioner, eventDispatcher EventPublisher) BaseOrchestrator {
	return BaseOrchestrator{
		eventType:       eventType,
		orderService:    orderService,
		eventDispatcher: eventDispatcher,
	}
}

// EventType returns the event type this orchestrator handles.
func (b *BaseOrchestrator) EventType() events.EventType {
	return b.eventType
}

// transitionAndPublish transitions the order to the next state and publishes the next event.
func (b *BaseOrchestrator) transitionAndPublish(ctx context.Context, orderID string, currentState, nextState models.OrderState) error {
	// Transition order state silently (orchestrator will dispatch event)
	order, err := b.orderService.TransitionOrderStateSilent(ctx, orderID, nextState)
	if err != nil {
		return err
	}

	// Publish next event to trigger the next orchestrator
	eventID := events.NewEventID()
	nextEvent := events.NewOrderEvent(eventID, order, currentState, nextState)
	b.eventDispatcher.Dispatch(nextEvent)

	return nil
}
