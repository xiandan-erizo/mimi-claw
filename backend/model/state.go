package model

// PetState enumerates the valid visual states for the pet.
const (
	StateIdle     = "idle"
	StateThinking = "thinking"
	StateSpeaking = "speaking"
	StateExcited  = "excited"
	StateError    = "error"
)

// ValidStates is the whitelist of accepted state values.
var ValidStates = map[string]bool{
	StateIdle:     true,
	StateThinking: true,
	StateSpeaking: true,
	StateExcited:  true,
	StateError:    true,
}
