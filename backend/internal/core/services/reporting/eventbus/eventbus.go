// Package eventbus provides an interface for event bus.
package eventbus

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type Event string

const (
	EventTagMutation         Event = "tags.mutation"
	EventItemMutation        Event = "items.mutation"
	EventLocationMutation    Event = "locations.mutation"
	EventEntityMutation      Event = "entity.mutation"
	EventUserMutation        Event = "user.mutation"
	EventExportMutation      Event = "export.mutation"
	EventImportMutation      Event = "import.mutation"
	EventWebhookEntityCreate Event = "entity.created"
	EventWebhookEntityUpdate Event = "entity.updated"
	EventWebhookEntityDelete Event = "entity.deleted"
)

type GroupMutationEvent struct {
	GID uuid.UUID
}

type EntityMutationEvent struct {
	GID      uuid.UUID
	EntityID uuid.UUID
	Payload  any
}

type eventData struct {
	event Event
	data  any
}

type EventBus struct {
	started bool
	ch      chan eventData

	mu          sync.RWMutex
	subscribers map[Event][]func(any)
}

func New() *EventBus {
	return &EventBus{
		ch: make(chan eventData, 100),
		subscribers: map[Event][]func(any){
			EventTagMutation:         {},
			EventItemMutation:        {},
			EventLocationMutation:    {},
			EventEntityMutation:      {},
			EventUserMutation:        {},
			EventExportMutation:      {},
			EventImportMutation:      {},
			EventWebhookEntityCreate: {},
			EventWebhookEntityUpdate: {},
			EventWebhookEntityDelete: {},
		},
	}
}

func (e *EventBus) Run(ctx context.Context) error {
	if e.started {
		panic("event bus already started")
	}

	e.started = true

	for {
		select {
		case <-ctx.Done():
			return nil
		case event := <-e.ch:
			e.mu.RLock()
			arr, ok := e.subscribers[event.event]
			e.mu.RUnlock()

			if !ok {
				continue
			}

			for _, fn := range arr {
				fn(event.data)
			}
		}
	}
}

func (e *EventBus) Publish(event Event, data any) {
	e.ch <- eventData{
		event: event,
		data:  data,
	}
}

func (e *EventBus) Subscribe(event Event, fn func(any)) {
	e.mu.Lock()
	defer e.mu.Unlock()

	arr, ok := e.subscribers[event]
	if !ok {
		arr = []func(any){}
	}

	e.subscribers[event] = append(arr, fn)
}
