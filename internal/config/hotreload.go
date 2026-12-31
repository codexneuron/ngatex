package config

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Watcher monitors the config file for changes and triggers reloads.
// It uses polling with file modification time checks for cross-platform support.
type Watcher struct {
	manager     *Manager
	interval    time.Duration
	cancel      context.CancelFunc
	wg          sync.WaitGroup
	logger      *slog.Logger
	onReload    func(cfg Config) // Optional callback after successful reload.
	lastModTime time.Time
}

// WatcherOption configures the Watcher.
type WatcherOption func(*Watcher)

// WithWatchInterval sets the polling interval for file changes.
func WithWatchInterval(d time.Duration) WatcherOption {
	return func(w *Watcher) {
		w.interval = d
	}
}

// WithOnReload sets a callback that fires after a successful hot reload.
func WithOnReload(fn func(cfg Config)) WatcherOption {
	return func(w *Watcher) {
		w.onReload = fn
	}
}

// WithLogger sets the logger for the watcher.
func WithLogger(l *slog.Logger) WatcherOption {
	return func(w *Watcher) {
		w.logger = l
	}
}

// NewWatcher creates a new config file watcher. Call Start() to begin watching.
func NewWatcher(manager *Manager, opts ...WatcherOption) *Watcher {
	w := &Watcher{
		manager:  manager,
		interval: 2 * time.Second,
		logger:   slog.Default(),
	}
	for _, opt := range opts {
		opt(w)
	}
	return w
}

// Start begins watching the config file for changes in a background goroutine.
func (w *Watcher) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel

	// Capture initial mod time.
	if info, err := os.Stat(w.manager.FilePath()); err == nil {
		w.lastModTime = info.ModTime()
	}

	w.wg.Add(1)
	go w.poll(ctx)
	w.logger.Info("config watcher started",
		"file", w.manager.FilePath(),
		"interval", w.interval.String(),
	)
}

// Stop halts the watcher and waits for the background goroutine to finish.
func (w *Watcher) Stop() {
	if w.cancel != nil {
		w.cancel()
	}
	w.wg.Wait()
	w.logger.Info("config watcher stopped")
}

// poll periodically checks the config file for modification time changes.
func (w *Watcher) poll(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.checkAndReload()
		}
	}
}

// checkAndReload compares the file's modification time and reloads if changed.
func (w *Watcher) checkAndReload() {
	absPath, err := filepath.Abs(w.manager.FilePath())
	if err != nil {
		w.logger.Error("config watcher: resolve path", "error", err)
		return
	}

	info, err := os.Stat(absPath)
	if err != nil {
		w.logger.Error("config watcher: stat file", "error", err, "file", absPath)
		return
	}

	modTime := info.ModTime()
	if !modTime.After(w.lastModTime) {
		return // No change.
	}

	w.logger.Info("config file changed, reloading", "file", absPath)
	w.lastModTime = modTime

	if err := w.manager.Load(); err != nil {
		w.logger.Error("config hot reload failed", "error", err)
		return
	}

	w.logger.Info("config hot reload successful")
	if w.onReload != nil {
		w.onReload(w.manager.Get())
	}
}
