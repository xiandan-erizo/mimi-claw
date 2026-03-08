package model

// PetEvent is the typed event envelope for all inbound/outbound pet actions.
type PetEvent struct {
	Version   string     `json:"version"`
	Type      string     `json:"type"` // "pet.state.set" | "pet.event"
	RequestID string     `json:"requestId"`
	Payload   PetPayload `json:"payload"`
}

// PetPayload carries the event-specific data.
type PetPayload struct {
	State   string `json:"state,omitempty"` // idle / thinking / speaking / excited / error
	Event   string `json:"event,omitempty"` // e.g. "task_completed"
	Message string `json:"message,omitempty"`
	TTLMs   int    `json:"ttlMs,omitempty"`
	Source  string `json:"source,omitempty"` // e.g. "openclaw:agent:pet-mimi"
}

// Event type constants.
const (
	EventTypeStateSet = "pet.state.set"
	EventTypePetEvent = "pet.event"
)

// ValidEventTypes whitelist.
var ValidEventTypes = map[string]bool{
	EventTypeStateSet: true,
	EventTypePetEvent: true,
}
