package orchestrator

import (
	"context"
	"fmt"
	"sync"

	"slice/internal/events"
)

// Factory creates and manages orchestrators using the factory pattern.
// It maintains a registry of orchestrators keyed by event type.
// Implements events.HandlerFactory interface.
type Factory struct {
	orchestrators map[events.EventType]Orchestrator
	mu            sync.RWMutex
}

// NewFactory creates a new orchestrator factory.
func NewFactory() *Factory {
	return &Factory{
		orchestrators: make(map[events.EventType]Orchestrator),
	}
}

// Register adds an orchestrator to the factory.
// Panics if an orchestrator for the same event type is already registered.
func (f *Factory) Register(o Orchestrator) {
	f.mu.Lock()
	defer f.mu.Unlock()

	eventType := o.EventType()
	if _, exists := f.orchestrators[eventType]; exists {
		panic(fmt.Sprintf("orchestrator for event type %s already registered", eventType))
	}
	f.orchestrators[eventType] = o
}

// Get returns the orchestrator for the given event type as an EventHandler.
// Returns nil if no orchestrator is registered for the event type.
// Implements events.HandlerFactory interface.
func (f *Factory) Get(eventType events.EventType) events.EventHandler {
	f.mu.RLock()
	defer f.mu.RUnlock()

	o, exists := f.orchestrators[eventType]
	if !exists {
		return nil
	}
	return &orchestratorAdapter{o}
}

// GetOrchestrator returns the orchestrator for the given event type.
// Returns nil if no orchestrator is registered for the event type.
func (f *Factory) GetOrchestrator(eventType events.EventType) Orchestrator {
	f.mu.RLock()
	defer f.mu.RUnlock()

	return f.orchestrators[eventType]
}

// GetAll returns all registered orchestrators.
func (f *Factory) GetAll() []Orchestrator {
	f.mu.RLock()
	defer f.mu.RUnlock()

	result := make([]Orchestrator, 0, len(f.orchestrators))
	for _, o := range f.orchestrators {
		result = append(result, o)
	}
	return result
}

// orchestratorAdapter adapts Orchestrator to events.EventHandler interface.
type orchestratorAdapter struct {
	o Orchestrator
}

func (a *orchestratorAdapter) Handle(ctx context.Context, event *events.OrderEvent) error {
	return a.o.Handle(ctx, event)
}

func (a *orchestratorAdapter) EventType() events.EventType {
	return a.o.EventType()
}
