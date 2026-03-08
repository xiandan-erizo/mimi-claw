package theme

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"mimi-claw/backend/model"
)

// Manager handles theme discovery and validation.
type Manager struct {
	themesDir string
}

// NewManager creates a theme manager for the given directory.
func NewManager(themesDir string) *Manager {
	return &Manager{themesDir: themesDir}
}

// GetThemesDir returns the resolved themes directory.
func GetThemesDir() string {
	cwd, _ := os.Getwd()
	devPath := filepath.Join(cwd, "themes")
	if info, err := os.Stat(devPath); err == nil && info.IsDir() {
		return devPath
	}
	home, _ := os.UserHomeDir()
	prodPath := filepath.Join(home, ".config", "mimi-claw", "themes")
	os.MkdirAll(prodPath, 0755)
	return prodPath
}

// GetThemes scans the directory and returns validated themes.
func (m *Manager) GetThemes() []model.ThemeInfo {
	var themes []model.ThemeInfo

	entries, err := os.ReadDir(m.themesDir)
	if err != nil {
		fmt.Println("Error reading themes dir:", err)
		return themes
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		manifestPath := filepath.Join(m.themesDir, entry.Name(), "manifest.json")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}

		var manifest model.ThemeManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			fmt.Printf("Bad manifest in %s: %v\n", entry.Name(), err)
			continue
		}

		// Validate renderer
		if manifest.Renderer != "css" && manifest.Renderer != "sprite" && manifest.Renderer != "live2d" {
			fmt.Printf("Unknown renderer %q in %s, skipping\n", manifest.Renderer, entry.Name())
			continue
		}

		manifest.Path = entry.Name()
		themes = append(themes, manifest.ToInfo())
	}
	return themes
}
