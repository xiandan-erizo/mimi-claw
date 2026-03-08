package model

// ThemeManifest is the on-disk schema for a theme pack.
type ThemeManifest struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Renderer     string            `json:"renderer"` // "css" | "sprite" | "live2d"
	Entry        ThemeEntry        `json:"entry"`
	StateMap     map[string]string `json:"stateMap"`
	Capabilities ThemeCaps         `json:"capabilities"`
	Path         string            `json:"-"` // internal, set at scan time
}

// ThemeEntry points to the renderer-specific entry files.
type ThemeEntry struct {
	CSS  string `json:"css,omitempty"`
	HTML string `json:"html,omitempty"`
}

// ThemeCaps declares what a theme supports.
type ThemeCaps struct {
	Bubble        bool `json:"bubble"`
	PointerEvents bool `json:"pointerEvents"`
}

// ThemeInfo is the subset sent to the frontend.
type ThemeInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Renderer     string            `json:"renderer"`
	Entry        ThemeEntry        `json:"entry"`
	StateMap     map[string]string `json:"stateMap"`
	Capabilities ThemeCaps         `json:"capabilities"`
}

// ToInfo converts a manifest to a frontend-safe ThemeInfo.
func (m *ThemeManifest) ToInfo() ThemeInfo {
	return ThemeInfo{
		ID:           m.ID,
		Name:         m.Name,
		Renderer:     m.Renderer,
		Entry:        m.Entry,
		StateMap:     m.StateMap,
		Capabilities: m.Capabilities,
	}
}
