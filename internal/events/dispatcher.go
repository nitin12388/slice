package events

import (
	"context"
	"log"
	"sync"
)

// EventHandler is the interface that orchestrators implement to handle events.
type EventHandler interface {
	Handle(ctx context.Context, event *OrderEvent) error
	EventType() EventType
}

// HandlerFactory provides handlers for event types.
type HandlerFactory interface {
	Get(eventType EventType) EventHandler
}

// Dispatcher consumes events from a channel and dispatches them to appropriate handlers.
// It runs as a separate goroutine processing events asynchronously.
type Dispatcher struct {
	eventChan      chan *OrderEvent
	factory        HandlerFactory
	workerCount    int
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
}

// DispatcherConfig holds configuration for the dispatcher.
type DispatcherConfig struct {
	// BufferSize is the size of the event channel buffer.
	BufferSize int
	// WorkerCount is the number of concurrent workers processing events.
	WorkerCount int
}

// DefaultDispatcherConfig returns default configuration.
func DefaultDispatcherConfig() DispatcherConfig {
	return DispatcherConfig{
		BufferSize:  100,
		WorkerCount: 5,
	}
}

// NewDispatcher creates a new event dispatcher.
func NewDispatcher(factory HandlerFactory, config DispatcherConfig) *Dispatcher {
	ctx, cancel := context.WithCancel(context.Background())
	return &Dispatcher{
		eventChan:   make(chan *OrderEvent, config.BufferSize),
		factory:     factory,
		workerCount: config.WorkerCount,
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start begins processing events from the channel.
// It spawns multiple worker goroutines to process events concurrently.
func (d *Dispatcher) Start() {
	log.Printf("[Dispatcher] Starting %d workers", d.workerCount)
	for i := 0; i < d.workerCount; i++ {
		d.wg.Add(1)
		go d.worker(i)
	}
}

// worker processes events from the channel.
func (d *Dispatcher) worker(id int) {
	defer d.wg.Done()
	log.Printf("[Dispatcher] Worker %d started", id)

	for {
		select {
		case <-d.ctx.Done():
			log.Printf("[Dispatcher] Worker %d shutting down", id)
			return
		case event, ok := <-d.eventChan:
			if !ok {
				log.Printf("[Dispatcher] Worker %d: channel closed", id)
				return
			}
			d.processEvent(id, event)
		}
	}
}

// processEvent handles a single event.
func (d *Dispatcher) processEvent(workerID int, event *OrderEvent) {
	log.Printf("[Dispatcher] Worker %d processing event %s (type: %s)", workerID, event.EventID, event.EventType)

	handler := d.factory.Get(event.EventType)
	if handler == nil {
		log.Printf("[Dispatcher] No handler registered for event type: %s", event.EventType)
		return
	}

	// Create a context for this event processing
	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()

	if err := handler.Handle(ctx, event); err != nil {
		log.Printf("[Dispatcher] Error handling event %s: %v", event.EventID, err)
		// TODO: Implement retry logic, dead letter queue, etc.
		return
	}

	log.Printf("[Dispatcher] Successfully processed event %s", event.EventID)
}

// Dispatch sends an event to the channel for processing.
// This is non-blocking if the channel has buffer space.
func (d *Dispatcher) Dispatch(event *OrderEvent) {
	select {
	case d.eventChan <- event:
		log.Printf("[Dispatcher] Event %s dispatched (type: %s)", event.EventID, event.EventType)
	default:
		log.Printf("[Dispatcher] WARNING: Event channel full, dropping event %s", event.EventID)
		// TODO: Implement backpressure handling, persistent queue, etc.
	}
}

// DispatchSync sends an event and waits for it to be processed.
// Use this when you need synchronous event handling.
func (d *Dispatcher) DispatchSync(ctx context.Context, event *OrderEvent) error {
	handler := d.factory.Get(event.EventType)
	if handler == nil {
		log.Printf("[Dispatcher] No handler registered for event type: %s", event.EventType)
		return nil
	}
	return handler.Handle(ctx, event)
}

// Stop gracefully shuts down the dispatcher.
// It waits for all in-flight events to be processed.
func (d *Dispatcher) Stop() {
	log.Println("[Dispatcher] Stopping...")
	d.cancel()
	close(d.eventChan)
	d.wg.Wait()
	log.Println("[Dispatcher] Stopped")
}

// EventChannel returns the event channel for direct access if needed.
func (d *Dispatcher) EventChannel() chan<- *OrderEvent {
	return d.eventChan
}


