package bridge

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"mimi-claw/backend/model"
)

// InboundServer listens for external PetEvents (e.g. from OpenClaw agents).
type InboundServer struct {
	port  string
	token string
	bus   *Bus
}

// NewInboundServer creates a server with a random bearer token.
func NewInboundServer(port string, bus *Bus) *InboundServer {
	token := generateToken()
	return &InboundServer{
		port:  port,
		token: token,
		bus:   bus,
	}
}

// Token returns the bearer token (printed to terminal on startup).
func (s *InboundServer) Token() string {
	return s.token
}

// Start begins listening. Should be called in a goroutine.
func (s *InboundServer) Start() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/action", s.handleAction)

	addr := "127.0.0.1:" + s.port
	fmt.Printf("┌─────────────────────────────────────────┐\n")
	fmt.Printf("│  🦞 Mimi-Claw Inbound Server            │\n")
	fmt.Printf("│  Listening: http://%s        │\n", addr)
	fmt.Printf("│  Token:     %s...     │\n", s.token[:12])
	fmt.Printf("└─────────────────────────────────────────┘\n")

	err := http.ListenAndServe(addr, mux)
	if err != nil {
		fmt.Printf("Inbound server failed: %v\n", err)
	}
}

func (s *InboundServer) handleAction(w http.ResponseWriter, r *http.Request) {
	// Method check
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	// Bearer token check
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != s.token {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusForbidden)
		return
	}

	// Decode event
	var event model.PetEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}

	// Version check
	if event.Version == "" {
		event.Version = "1.0"
	}

	// Type whitelist
	if !model.ValidEventTypes[event.Type] {
		http.Error(w, `{"error":"unknown event type"}`, http.StatusBadRequest)
		return
	}

	// Publish
	ok := s.bus.Publish(event)
	w.Header().Set("Content-Type", "application/json")
	if !ok {
		json.NewEncoder(w).Encode(map[string]string{"status": "duplicate"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
