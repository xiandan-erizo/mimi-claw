package backend

import (
	"context"
	"fmt"

	"mimi-claw/backend/bridge"
	"mimi-claw/backend/model"
	"mimi-claw/backend/theme"

	"github.com/google/uuid"
)

// App is the Wails application glue. It owns the bus, client, and server.
type App struct {
	ctx    context.Context
	bus    *bridge.Bus
	client *bridge.OpenClawClient
	server *bridge.InboundServer
	themes *theme.Manager
}

// NewApp creates the application with all subsystems.
func NewApp(themesDir string) *App {
	bus := bridge.NewBus()
	return &App{
		bus:    bus,
		client: bridge.NewOpenClawClient(),
		server: bridge.NewInboundServer("18080", bus),
		themes: theme.NewManager(themesDir),
	}
}

// Startup is called by Wails on app start.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.bus.SetContext(ctx)
	go a.server.Start()
}

// GetThemes returns the list of available themes for the frontend.
func (a *App) GetThemes() []model.ThemeInfo {
	return a.themes.GetThemes()
}

// SendMessage sends a chat message to the pet-mimi agent via OpenClaw.
// Runs async so the UI doesn't block.
func (a *App) SendMessage(message string) {
	go func() {
		reply, err := a.client.SendToAgent("pet-mimi", message)
		if err != nil {
			fmt.Printf("OpenClaw error: %v\n", err)
			a.bus.Publish(model.PetEvent{
				Version:   "1.0",
				Type:      model.EventTypeStateSet,
				RequestID: uuid.New().String(),
				Payload: model.PetPayload{
					State:   model.StateError,
					Message: "连接失败 😿",
					TTLMs:   5000,
				},
			})
			return
		}

		fmt.Printf("OpenClaw reply: %s\n", reply)
		a.bus.Publish(model.PetEvent{
			Version:   "1.0",
			Type:      model.EventTypeStateSet,
			RequestID: uuid.New().String(),
			Payload: model.PetPayload{
				State:   model.StateSpeaking,
				Message: reply,
				TTLMs:   6000,
				Source:  "openclaw:agent:pet-mimi",
			},
		})
	}()
}

// InboundToken returns the bearer token for the inbound server (for debugging).
func (a *App) InboundToken() string {
	return a.server.Token()
}
