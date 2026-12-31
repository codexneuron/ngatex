package uiapi

import (
	"io"
	"io/fs"
	"net/http"
	"strings"
)

// webFS holds the embedded web assets.
var webFS fs.FS

// SetWebFS sets the embedded filesystem for the web dashboard.
// Accepts embed.FS or any fs.FS implementation.
func SetWebFS(f fs.FS) {
	webFS = f
}

// WebHandler returns an http.Handler that serves the embedded web dashboard
// with HTML5 History API fallback support for Single Page Applications (SPA).
func WebHandler() http.Handler {
	if webFS == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Web dashboard not embedded", http.StatusNotFound)
		})
	}
	fileServer := http.FileServer(http.FS(webFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" || path == "index.html" {
			fileServer.ServeHTTP(w, r)
			return
		}

		// Check if the requested file exists in webFS
		f, err := webFS.Open(path)
		if err == nil {
			stat, statErr := f.Stat()
			_ = f.Close()
			if statErr == nil && !stat.IsDir() {
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// Fallback to index.html for SPA browser router routes (e.g., /routes, /services)
		indexFile, err := webFS.Open("index.html")
		if err != nil {
			http.Error(w, "index.html not found", http.StatusNotFound)
			return
		}
		defer indexFile.Close()

		stat, err := indexFile.Stat()
		if err != nil {
			http.Error(w, "index.html stat error", http.StatusInternalServerError)
			return
		}

		rs, ok := indexFile.(io.ReadSeeker)
		if !ok {
			buf, err := io.ReadAll(indexFile)
			if err != nil {
				http.Error(w, "index.html read error", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(buf)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", stat.ModTime(), rs)
	})
}
