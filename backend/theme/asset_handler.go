package theme

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// AssetHandler serves theme files from disk under /themes/<id>/...
type AssetHandler struct {
	themesDir string
}

// NewAssetHandler creates a handler for the given themes directory.
func NewAssetHandler(themesDir string) *AssetHandler {
	return &AssetHandler{themesDir: themesDir}
}

func (h *AssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// r.URL.Path = "/themes/default_lobster/style.css"
	requestedPath := strings.TrimPrefix(r.URL.Path, "/themes/")
	if requestedPath == r.URL.Path {
		// Not a theme request, let Wails handle it
		return
	}

	fullPath := filepath.Join(h.themesDir, requestedPath)

	// Security: prevent directory traversal
	absThemes, _ := filepath.Abs(h.themesDir)
	absTarget, _ := filepath.Abs(fullPath)
	if !strings.HasPrefix(absTarget, absThemes) {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	// Content-Type
	ct := http.DetectContentType(data)
	switch {
	case strings.HasSuffix(fullPath, ".css"):
		ct = "text/css; charset=utf-8"
	case strings.HasSuffix(fullPath, ".js"):
		ct = "application/javascript; charset=utf-8"
	case strings.HasSuffix(fullPath, ".json"):
		ct = "application/json; charset=utf-8"
	case strings.HasSuffix(fullPath, ".html"):
		ct = "text/html; charset=utf-8"
	case strings.HasSuffix(fullPath, ".svg"):
		ct = "image/svg+xml"
	}

	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(data)
}
