package observability

import (
	"sync"
	"time"
)

type EventType string

const (
	EventCaptureStarted   EventType = "CaptureStarted"
	EventCaptureFinished  EventType = "CaptureFinished"
	EventRestoreStarted   EventType = "RestoreStarted"
	EventRestoreFinished  EventType = "RestoreFinished"
	EventPluginStarted    EventType = "PluginStarted"
	EventPluginFinished   EventType = "PluginFinished"
	EventRetry            EventType = "Retry"
	EventFailure          EventType = "Failure"
	EventCancellation     EventType = "Cancellation"
	EventValidation       EventType = "Validation"
	EventVerification     EventType = "Verification"
)

type Event struct {
	ID          string
	ExecutionID string
	Type        EventType
	Timestamp   time.Time
	Payload     map[string]any
}

type Subscriber interface {
	OnEvent(event Event)
}

type EventBus struct {
	mu          sync.RWMutex
	subscribers map[EventType][]Subscriber
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[EventType][]Subscriber),
	}
}

func (b *EventBus) Subscribe(eventType EventType, sub Subscriber) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[eventType] = append(b.subscribers[eventType], sub)
}

func (b *EventBus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if subs, ok := b.subscribers[event.Type]; ok {
		for _, sub := range subs {
			// In a real system, you might dispatch this asynchronously
			// to avoid blocking the publisher. For this scale, sync is fine.
			sub.OnEvent(event)
		}
	}
}
