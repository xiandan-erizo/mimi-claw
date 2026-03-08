package bridge

import (
	"context"
	"sync"

	"mimi-claw/backend/model"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bus is the internal event bus that forwards PetEvents to the frontend.
type Bus struct {
	ctx  context.Context
	mu   sync.Mutex
	seen map[string]bool // requestId dedup
}

// NewBus creates a new event bus.
func NewBus() *Bus {
	return &Bus{
		seen: make(map[string]bool),
	}
}

// SetContext binds the Wails context for EventsEmit.
func (b *Bus) SetContext(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ctx = ctx
}

// Publish sends a PetEvent to the frontend via Wails EventsEmit.
// Returns false if the event was a duplicate (same requestId).
func (b *Bus) Publish(event model.PetEvent) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Dedup by requestId
	if event.RequestID != "" {
		if b.seen[event.RequestID] {
			return false
		}
		b.seen[event.RequestID] = true
	}

	if b.ctx != nil {
		runtime.EventsEmit(b.ctx, "pet_event", event)
	}
	return true
}
