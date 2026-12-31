// Package compression implements gzip response compression.
package compression

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/saim-sahabir/ngatex/internal/gateway/features"
)

// Compression implements the features.Feature interface for response compression.
type Compression struct {
	mu        sync.RWMutex
	enabled   bool
	minLength int
}

// New creates a new compression feature.
func New(minLength int) *Compression {
	return &Compression{
		enabled:   true,
		minLength: minLength,
	}
}

func (c *Compression) Name() string { return "compression" }

func (c *Compression) Configure(cfg json.RawMessage) error {
	var conf struct {
		Enabled   *bool `json:"enabled"`
		MinLength *int  `json:"min_length"`
	}
	if err := json.Unmarshal(cfg, &conf); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if conf.Enabled != nil {
		c.enabled = *conf.Enabled
	}
	if conf.MinLength != nil {
		c.minLength = *conf.MinLength
	}
	return nil
}

func (c *Compression) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.Enabled() {
			next.ServeHTTP(w, r)
			return
		}

		// Check if client accepts gzip.
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		c.mu.RLock()
		minLen := c.minLength
		c.mu.RUnlock()

		gzw := &gzipResponseWriter{ResponseWriter: w, minLength: minLen}
		defer gzw.Close()

		next.ServeHTTP(gzw, r)
	})
}

func (c *Compression) Enabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

func (c *Compression) SetEnabled(v bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = v
}

type gzipResponseWriter struct {
	http.ResponseWriter
	minLength   int
	writer      *gzip.Writer
	buf         []byte
	statusCode  int
	headersSent bool
	bypass      bool
}

func (gzw *gzipResponseWriter) WriteHeader(statusCode int) {
	gzw.statusCode = statusCode
}

func (gzw *gzipResponseWriter) Write(b []byte) (int, error) {
	if gzw.bypass {
		return gzw.ResponseWriter.Write(b)
	}
	if gzw.writer != nil {
		return gzw.writer.Write(b)
	}

	// Check if Content-Length header is set and less than minLength.
	if clStr := gzw.Header().Get("Content-Length"); clStr != "" {
		var cl int
		if _, err := fmt.Sscanf(clStr, "%d", &cl); err == nil && cl < gzw.minLength {
			gzw.bypass = true
			gzw.writeHeaders()
			return gzw.ResponseWriter.Write(b)
		}
	}

	gzw.buf = append(gzw.buf, b...)
	if len(gzw.buf) >= gzw.minLength {
		if err := gzw.startGzip(); err != nil {
			return 0, err
		}
	}
	return len(b), nil
}

func (gzw *gzipResponseWriter) writeHeaders() {
	if !gzw.headersSent {
		if gzw.statusCode != 0 {
			gzw.ResponseWriter.WriteHeader(gzw.statusCode)
		}
		gzw.headersSent = true
	}
}

func (gzw *gzipResponseWriter) startGzip() error {
	gzw.Header().Set("Content-Encoding", "gzip")
	gzw.Header().Del("Content-Length")
	gzw.writeHeaders()

	gz := gzip.NewWriter(gzw.ResponseWriter)
	gzw.writer = gz

	if len(gzw.buf) > 0 {
		_, err := gzw.writer.Write(gzw.buf)
		gzw.buf = nil
		return err
	}
	return nil
}

func (gzw *gzipResponseWriter) Close() error {
	if gzw.bypass {
		return nil
	}
	if gzw.writer != nil {
		return gzw.writer.Close()
	}

	// Under minLength, send uncompressed.
	gzw.writeHeaders()
	if len(gzw.buf) > 0 {
		_, err := gzw.ResponseWriter.Write(gzw.buf)
		return err
	}
	return nil
}

var _ features.Feature = (*Compression)(nil)
