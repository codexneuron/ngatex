package cli

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/saim-sahabir/ngatex/internal/auth"
	"github.com/saim-sahabir/ngatex/internal/cache"
	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/gateway"
	"github.com/saim-sahabir/ngatex/internal/gateway/features"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/circuitbreaker"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/compression"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/cors"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/ratelimit"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/timeout"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/transform"
	"github.com/saim-sahabir/ngatex/internal/storage"
	"github.com/saim-sahabir/ngatex/internal/uiapi"
)

const pidFileName = "ngatex.pid"

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the NGateX gateway server",
	Long: `Start the NGateX gateway server, loading configuration and proxying traffic.

Example:
  ngatex start
  ngatex start -c /etc/ngatex/config.yaml
  ngatex start --verbose`,
	RunE: runStart,
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Gracefully stop the NGateX gateway server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return stopRunningServer()
	},
}

var restartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the NGateX gateway server",
	Long: `Restart the NGateX gateway server, stopping any running instance and launching with updated configuration.

Example:
  ngatex restart
  ngatex restart -c /etc/ngatex/config.yaml`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Restarting NGateX gateway server...")
		if _, err := os.ReadFile(pidFileName); err == nil {
			_ = stopRunningServer()
			time.Sleep(1 * time.Second)
		} else {
			fmt.Println("No active PID file found. Launching new NGateX instance...")
		}
		return runStart(cmd, args)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the NGateX version",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Printf("NGateX %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(restartCmd)
	rootCmd.AddCommand(versionCmd)
}

func writePID() error {
	pid := os.Getpid()
	return os.WriteFile(pidFileName, []byte(strconv.Itoa(pid)), 0644)
}

func removePID() {
	_ = os.Remove(pidFileName)
}

func stopRunningServer() error {
	data, err := os.ReadFile(pidFileName)
	if err != nil {
		fmt.Println("No active NGateX instance found (ngatex.pid not present).")
		return nil
	}
	pidStr := strings.TrimSpace(string(data))
	pid, err := strconv.Atoi(pidStr)
	if err != nil {
		removePID()
		return fmt.Errorf("invalid pid in %s: %w", pidFileName, err)
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		removePID()
		return fmt.Errorf("failed to find process %d: %w", pid, err)
	}

	fmt.Printf("Stopping NGateX gateway server (PID %d)...\n", pid)
	_ = proc.Kill()
	removePID()
	fmt.Println("NGateX gateway server stopped.")
	return nil
}

func runStart(cmd *cobra.Command, args []string) error {
	_ = writePID()
	defer removePID()

	cfgPath, _ := cmd.Flags().GetString("config")
	verbose, _ := cmd.Flags().GetBool("verbose")

	// --- Structured logging ---
	logLevel := slog.LevelInfo
	if verbose {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("loading configuration", "path", cfgPath)

	// --- Configuration ---
	cfgMgr, err := config.NewManager(cfgPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	cfg := cfgMgr.Get()
	logger.Info("configuration loaded",
		"server.host", cfg.Server.Host,
		"server.port", cfg.Server.Port,
		"database.driver", cfg.Database.Driver,
		"cache.driver", cfg.Cache.Driver,
		"routes", len(cfg.Routes),
	)

	// --- Storage ---
	ctx := context.Background()
	store, err := storage.NewProvider(cfg.Database.Driver)
	if err != nil {
		return fmt.Errorf("failed to create storage provider: %w", err)
	}
	if err := store.Init(ctx, storage.Config{
		Driver: cfg.Database.Driver,
		DSN:    cfg.Database.DSN,
	}); err != nil {
		return fmt.Errorf("failed to init storage: %w", err)
	}
	defer store.Close()
	logger.Info("storage initialized", "driver", cfg.Database.Driver)

	// Sync routes from database into active config manager
	if dbRoutes, err := store.ListRoutes(ctx); err == nil && len(dbRoutes) > 0 {
		var routes []config.RouteConfig
		for _, r := range dbRoutes {
			var methods []string
			if r.Methods != "" {
				parts := strings.Split(r.Methods, ",")
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						methods = append(methods, p)
					}
				}
			}
			routes = append(routes, config.RouteConfig{
				ID:              r.ID,
				ProjectID:       r.ProjectID,
				Path:            r.Path,
				Methods:         methods,
				Upstream:        r.Upstream,
				StripPrefix:     r.StripPrefix,
				Version:         r.Version,
				TimeoutMs:       r.TimeoutMs,
				ManageRedirects: r.ManageRedirects,
				RateLimitRPS:    r.RateLimitRPS,
				RateLimitBurst:  r.RateLimitBurst,
			})
		}
		activeCfg := cfgMgr.Get()
		activeCfg.Routes = routes
		_ = cfgMgr.Save(activeCfg)
	}

	// --- Cache ---
	cacheP, err := cache.NewProvider(cfg.Cache.Driver, cfg.Cache.RedisURL)
	if err != nil {
		return fmt.Errorf("failed to create cache provider: %w", err)
	}
	defer cacheP.Close()
	logger.Info("cache initialized", "driver", cfg.Cache.Driver)

	// --- Feature Registry ---
	registry := features.NewRegistry()
	registry.Register(ratelimit.New(
		cfg.Features.RateLimit.RequestsPerSecond,
		cfg.Features.RateLimit.Burst,
	))
	registry.Register(circuitbreaker.New(5, 30*time.Second))
	registry.Register(timeout.New(cfg.Features.Timeout.DefaultMs))
	registry.Register(cors.New(
		[]string{"*"}, // Default: allow all origins
		[]string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		[]string{"Content-Type", "Authorization", "X-API-Key"},
		3600,
	))
	registry.Register(compression.New(1024))
	registry.Register(transform.New())
	logger.Info("feature nodes registered", "count", len(registry.List()))

	// --- Management UI/API Server ---
	jwtSecret := cfg.Auth.JWT.Secret
	if jwtSecret == "" {
		return fmt.Errorf("failed to start: authentication JWT secret is not configured in config file (auth.jwt.secret)")
	}
	jwtAuth := auth.NewJWTAuthenticator(auth.JWTConfig{Secret: jwtSecret})
	authChain := auth.NewChain(jwtAuth)

	apiServer := uiapi.NewServer(uiapi.ServerConfig{
		Store:     store,
		Cache:     cacheP,
		ConfigMgr: cfgMgr,
		Registry:  registry,
		AuthChain: authChain,
		Logger:    logger,
	})

	adminPort := cfg.Server.AdminPort
	if adminPort == 0 {
		adminPort = cfg.Server.Port + 1
	}

	adminMgr := NewAdminServerManager(cfg.Server.Host, adminPort, apiServer, logger)
	apiServer.SetPortChangeCallback(func(host string, port int, newAdminPort int) {
		_ = adminMgr.Rebind(host, newAdminPort)
	})
	if err := adminMgr.Start(); err != nil {
		logger.Error("failed to start management API", "error", err)
	}

	// --- Gateway ---
	gw := gateway.New(cfgMgr, logger)

	// Handle shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigCh
		logger.Info("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		_ = adminMgr.Shutdown(shutdownCtx)
	}()

	return gw.Start(ctx)
}

type AdminServerManager struct {
	mu       sync.Mutex
	host     string
	port     int
	handler  http.Handler
	logger   *slog.Logger
	server   *http.Server
	listener net.Listener
}

func NewAdminServerManager(host string, port int, handler http.Handler, logger *slog.Logger) *AdminServerManager {
	return &AdminServerManager{
		host:    host,
		port:    port,
		handler: handler,
		logger:  logger,
	}
}

func createListener(host string, port int) (net.Listener, error) {
	addr := fmt.Sprintf("%s:%d", host, port)
	if host == "" || host == "0.0.0.0" {
		addr = fmt.Sprintf(":%d", port)
	}

	var l net.Listener
	var err error
	for attempts := 0; attempts < 5; attempts++ {
		l, err = net.Listen("tcp", addr)
		if err == nil {
			return l, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, fmt.Errorf("failed to bind tcp %s: %w", addr, err)
}

func (m *AdminServerManager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	l, err := createListener(m.host, m.port)
	if err != nil {
		return fmt.Errorf("admin server listener: %w", err)
	}
	m.listener = l
	addr := fmt.Sprintf("%s:%d", m.host, m.port)
	m.server = &http.Server{
		Addr:         addr,
		Handler:      m.handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func(srv *http.Server, lis net.Listener, a string, p int) {
		m.logger.Info("management API started", "addr", a, "port", p)
		if err := srv.Serve(lis); err != nil && err != http.ErrServerClosed {
			m.logger.Error("management API error", "error", err)
		}
	}(m.server, m.listener, addr, m.port)

	return nil
}

func (m *AdminServerManager) Rebind(newHost string, newPort int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if newHost == "" {
		newHost = "0.0.0.0"
	}
	if newHost == m.host && newPort == m.port {
		return nil
	}

	m.logger.Info("rebinding management API server", "old_port", m.port, "new_port", newPort, "host", newHost)
	newL, err := createListener(newHost, newPort)
	if err != nil {
		m.logger.Error("failed to create new listener for management API", "error", err)
		return err
	}

	oldServer := m.server
	oldListener := m.listener

	m.host = newHost
	m.port = newPort
	m.listener = newL

	newAddr := fmt.Sprintf("%s:%d", newHost, newPort)
	m.server = &http.Server{
		Addr:         newAddr,
		Handler:      m.handler,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func(srv *http.Server, lis net.Listener, a string, p int) {
		m.logger.Info("management API rebound and listening", "addr", a, "port", p)
		if err := srv.Serve(lis); err != nil && err != http.ErrServerClosed {
			m.logger.Error("management API error on new port", "error", err)
		}
	}(m.server, newL, newAddr, newPort)

	if oldServer != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = oldServer.Shutdown(ctx)
			if oldListener != nil {
				_ = oldListener.Close()
			}
		}()
	}

	return nil
}

func (m *AdminServerManager) Shutdown(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.server != nil {
		_ = m.server.Shutdown(ctx)
	}
	if m.listener != nil {
		_ = m.listener.Close()
	}
	return nil
}
