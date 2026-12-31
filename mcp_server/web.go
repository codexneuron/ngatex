package mcp_server

import (
	"embed"
	"io"
	"net/http"
)

//go:embed web/index.html
var WebFS embed.FS

// WebHandler returns an http.Handler that serves the embedded MCP Developer Studio.
func WebHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, err := WebFS.Open("web/index.html")
		if err != nil {
			http.Error(w, "MCP Web UI not found", http.StatusNotFound)
			return
		}
		defer f.Close()

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.Copy(w, f)
	})
}
