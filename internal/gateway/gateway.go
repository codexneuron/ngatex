// Package gateway implements the core gateway engine.
// It orchestrates the feature chain, routing, and proxying of requests.
package gateway

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/saim-sahabir/ngatex/internal/auth/rbac"
	"github.com/saim-sahabir/ngatex/internal/certificate"
	"github.com/saim-sahabir/ngatex/internal/config"
	"github.com/saim-sahabir/ngatex/internal/discovery"
	"github.com/saim-sahabir/ngatex/internal/gateway/features/ratelimit"
	"github.com/saim-sahabir/ngatex/internal/proxy"
	"github.com/saim-sahabir/ngatex/internal/routing"
)

// Gateway is the core gateway engine that manages the request pipeline.
type Gateway struct {
	mu                sync.Mutex
	configMgr         *config.Manager
	watcher           *config.Watcher
	table             *routing.Table
	servers           []*http.Server
	listeners         []net.Listener
	currentHost       string
	currentPorts      []int
	logger            *slog.Logger
	discoveryProvider *discovery.StaticProvider
	loadBalancer      *discovery.LoadBalancer
	healthChecker     *discovery.HealthChecker
	serviceProxies    map[string]map[string]*proxy.ReverseProxy
	certProvider      certificate.Provider
}

// New creates a new Gateway instance from the given config manager.
func New(cfgMgr *config.Manager, logger *slog.Logger) *Gateway {
	// Apply initial dynamic roles configurations.
	rbac.UpdateFromConfig(cfgMgr.Get().Roles)

	return &Gateway{
		configMgr:         cfgMgr,
		table:             routing.NewTable(logger),
		logger:            logger,
		discoveryProvider: discovery.NewStaticProvider(),
		loadBalancer:      discovery.NewLoadBalancer(),
		serviceProxies:    make(map[string]map[string]*proxy.ReverseProxy),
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

// registerServices registers service configs into static discovery.
func (gw *Gateway) registerServices(services []config.ServiceConfig) {
	for _, svc := range services {
		var endpoints []discovery.Endpoint
		for _, ep := range svc.Endpoints {
			endpoints = append(endpoints, discovery.Endpoint{
				Address: ep.Address,
				Port:    ep.Port,
				Healthy: true,
				Weight:  ep.Weight,
			})
		}
		gw.discoveryProvider.Register(&discovery.Service{
			ID:           svc.ID,
			Name:         svc.ID,
			Endpoints:    endpoints,
			LoadBalancer: svc.LoadBalancer,
		})
	}
}

// rebuildServiceProxies creates ReverseProxy instances for all service endpoints.
func (gw *Gateway) rebuildServiceProxies(services []config.ServiceConfig) {
	gw.mu.Lock()
	defer gw.mu.Unlock()

	gw.serviceProxies = make(map[string]map[string]*proxy.ReverseProxy)
	for _, svc := range services {
		gw.serviceProxies[svc.ID] = make(map[string]*proxy.ReverseProxy)
		for _, ep := range svc.Endpoints {
			targetURL := fmt.Sprintf("http://%s:%d", ep.Address, ep.Port)
			rp, err := proxy.New(targetURL, proxy.WithLogger(gw.logger))
			if err != nil {
				gw.logger.Error("failed to create proxy for service endpoint",
					"service_id", svc.ID,
					"endpoint", targetURL,
					"error", err,
				)
				continue
			}
			gw.serviceProxies[svc.ID][fmt.Sprintf("%s:%d", ep.Address, ep.Port)] = rp
		}
	}
}

// Start initializes the route table, builds the handler, and starts
// the HTTP server. It blocks until the server is shut down.
func (gw *Gateway) Start(ctx context.Context) error {
	cfg := gw.configMgr.Get()
	gw.currentHost = cfg.Server.Host

	// Resolve the ports to listen on
	var ports []int
	if len(cfg.Server.Ports) > 0 {
		ports = cfg.Server.Ports
	} else if cfg.Server.Port != 0 {
		ports = []int{cfg.Server.Port}
	} else {
		ports = []int{8085} // default gateway port
	}
	gw.currentPorts = ports

	// Register services and proxies.
	gw.registerServices(cfg.Services)
	gw.rebuildServiceProxies(cfg.Services)

	// Start health checker.
	var serviceNames []string
	for _, svc := range cfg.Services {
		serviceNames = append(serviceNames, svc.ID)
	}
	if len(serviceNames) > 0 {
		gw.healthChecker = discovery.NewHealthChecker(gw.discoveryProvider, serviceNames, 10*time.Second, gw.logger)
		gw.healthChecker.Start()
	}

	// Build the initial route table.
	gw.table.UpdateRoutes(cfg.Routes)

	// Build the HTTP handler from routes.
	handler := gw.buildHandler()

	var tlsConfig *tls.Config
	if cfg.TLS.Enabled {
		prov, err := certificate.NewProvider(cfg.TLS)
		if err != nil {
			return fmt.Errorf("gateway create certificate provider: %w", err)
		}
		gw.certProvider = prov
		tlsConfig = &tls.Config{
			GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
				gw.mu.Lock()
				p := gw.certProvider
				gw.mu.Unlock()
				if p == nil {
					return nil, fmt.Errorf("tls enabled but no cert provider")
				}
				return p.GetCertificate(ctx, hello.ServerName)
			},
		}
	}

	// Create listeners for all ports
	var listeners []net.Listener
	var servers []*http.Server
	for _, port := range ports {
		l, err := createListener(gw.currentHost, port)
		if err != nil {
			// Clean up already created listeners
			for _, lis := range listeners {
				_ = lis.Close()
			}
			return fmt.Errorf("gateway create listener on port %d: %w", port, err)
		}
		if tlsConfig != nil {
			l = tls.NewListener(l, tlsConfig)
		}
		listeners = append(listeners, l)

		addr := fmt.Sprintf("%s:%d", gw.currentHost, port)
		srv := &http.Server{
			Addr:         addr,
			Handler:      handler,
			TLSConfig:    tlsConfig,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
		}
		servers = append(servers, srv)
	}

	gw.mu.Lock()
	gw.listeners = listeners
	gw.servers = servers
	gw.mu.Unlock()

	// Start config hot-reload watcher.
	gw.watcher = config.NewWatcher(gw.configMgr,
		config.WithLogger(gw.logger),
		config.WithOnReload(func(newCfg config.Config) {
			// Update dynamic RBAC permissions!
			rbac.UpdateFromConfig(newCfg.Roles)

			gw.logger.Info("hot reload: rebuilding route table")

			// Rebuild certificate provider if new settings are enabled/different.
			gw.mu.Lock()
			var newCertProvider certificate.Provider
			if newCfg.TLS.Enabled {
				prov, err := certificate.NewProvider(newCfg.TLS)
				if err == nil {
					newCertProvider = prov
				} else {
					gw.logger.Error("failed to rebuild certificate provider on reload", "error", err)
				}
			}
			oldCertProvider := gw.certProvider
			gw.certProvider = newCertProvider
			gw.mu.Unlock()

			if oldCertProvider != nil {
				_ = oldCertProvider.Close()
			}

			gw.registerServices(newCfg.Services)
			gw.rebuildServiceProxies(newCfg.Services)
			gw.table.UpdateRoutes(newCfg.Routes)

			if gw.healthChecker != nil {
				gw.healthChecker.Stop()
			}
			var newServiceNames []string
			for _, s := range newCfg.Services {
				newServiceNames = append(newServiceNames, s.ID)
			}
			if len(newServiceNames) > 0 {
				gw.healthChecker = discovery.NewHealthChecker(gw.discoveryProvider, newServiceNames, 10*time.Second, gw.logger)
				gw.healthChecker.Start()
			}

			// Update HTTP handler on all running servers
			newHandler := gw.buildHandler()
			gw.mu.Lock()
			for _, srv := range gw.servers {
				srv.Handler = newHandler
			}
			gw.mu.Unlock()

			// Check if gateway ports or host changed
			portsChanged := false
			newPorts := newCfg.Server.Ports
			if len(newPorts) == 0 && newCfg.Server.Port != 0 {
				newPorts = []int{newCfg.Server.Port}
			} else if len(newPorts) == 0 {
				newPorts = []int{8085}
			}

			if len(newPorts) != len(gw.currentPorts) {
				portsChanged = true
			} else {
				for i, p := range newPorts {
					if p != gw.currentPorts[i] {
						portsChanged = true
						break
					}
				}
			}

			if portsChanged || (newCfg.Server.Host != "" && newCfg.Server.Host != gw.currentHost) {
				newHost := newCfg.Server.Host
				if newHost == "" {
					newHost = "0.0.0.0"
				}
				gw.logger.Info("rebinding gateway servers to new address/ports", "old_ports", gw.currentPorts, "new_ports", newPorts, "host", newHost)

				var newTlsConfig *tls.Config
				if newCfg.TLS.Enabled {
					newTlsConfig = &tls.Config{
						GetCertificate: func(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
							gw.mu.Lock()
							prov := gw.certProvider
							gw.mu.Unlock()
							if prov == nil {
								return nil, fmt.Errorf("tls enabled but no cert provider")
							}
							return prov.GetCertificate(context.Background(), hello.ServerName)
						},
					}
				}

				var newListeners []net.Listener
				var newServers []*http.Server
				var err error
				for _, port := range newPorts {
					var l net.Listener
					l, err = createListener(newHost, port)
					if err != nil {
						break
					}
					if newTlsConfig != nil {
						l = tls.NewListener(l, newTlsConfig)
					}
					newListeners = append(newListeners, l)

					addr := fmt.Sprintf("%s:%d", newHost, port)
					srv := &http.Server{
						Addr:         addr,
						Handler:      newHandler,
						TLSConfig:    newTlsConfig,
						ReadTimeout:  30 * time.Second,
						WriteTimeout: 30 * time.Second,
						IdleTimeout:  120 * time.Second,
					}
					newServers = append(newServers, srv)
				}

				if err != nil {
					gw.logger.Error("failed to rebind gateway servers", "error", err)
					for _, lis := range newListeners {
						_ = lis.Close()
					}
				} else {
					gw.mu.Lock()
					oldServers := gw.servers
					oldListeners := gw.listeners

					gw.currentHost = newHost
					gw.currentPorts = newPorts
					gw.listeners = newListeners
					gw.servers = newServers
					gw.mu.Unlock()

					// Start new servers
					for i, srv := range newServers {
						go func(s *http.Server, lis net.Listener, addr string) {
							gw.logger.Info("NGateX gateway rebound and listening", "addr", addr)
							if err := s.Serve(lis); err != nil && err != http.ErrServerClosed {
								gw.logger.Error("gateway server error on new port", "error", err)
							}
						}(srv, newListeners[i], srv.Addr)
					}

					// Shutdown old servers
					if len(oldServers) > 0 {
						go func() {
							ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							var wg sync.WaitGroup
							for _, oldS := range oldServers {
								wg.Add(1)
								go func(srv *http.Server) {
									defer wg.Done()
									_ = srv.Shutdown(ctxTimeout)
								}(oldS)
							}
							wg.Wait()
							for _, oldL := range oldListeners {
								_ = oldL.Close()
							}
						}()
					}
				}
			}
		}),
	)
	gw.watcher.Start()

	// Graceful shutdown on signals.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	errCh := make(chan error, len(servers))
	for i, srv := range servers {
		go func(s *http.Server, lis net.Listener, addr string) {
			gw.logger.Info("NGateX gateway started", "addr", addr)
			if err := s.Serve(lis); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		}(srv, listeners[i], srv.Addr)
	}

	select {
	case <-ctx.Done():
		gw.logger.Info("context cancelled, shutting down")
	case sig := <-sigCh:
		gw.logger.Info("received signal, shutting down", "signal", sig)
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("server error: %w", err)
		}
	}

	return gw.Shutdown()
}

// Shutdown gracefully stops the gateway.
func (gw *Gateway) Shutdown() error {
	// Stop the config watcher.
	if gw.watcher != nil {
		gw.watcher.Stop()
	}

	// Stop health checker.
	if gw.healthChecker != nil {
		gw.healthChecker.Stop()
	}

	// Stop certificate provider.
	if gw.certProvider != nil {
		_ = gw.certProvider.Close()
	}

	// Graceful HTTP server shutdown.
	cfg := gw.configMgr.Get()
	timeout := time.Duration(cfg.Server.GracefulTimeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	gw.logger.Info("graceful shutdown", "timeout", timeout.String())

	var lastErr error
	var errMu sync.Mutex
	gw.mu.Lock()
	servers := gw.servers
	listeners := gw.listeners
	gw.mu.Unlock()

	var wg sync.WaitGroup
	for _, srv := range servers {
		wg.Add(1)
		go func(s *http.Server) {
			defer wg.Done()
			if err := s.Shutdown(ctx); err != nil {
				errMu.Lock()
				lastErr = err
				errMu.Unlock()
			}
		}(srv)
	}
	wg.Wait()

	for _, lis := range listeners {
		_ = lis.Close()
	}

	gw.logger.Info("NGateX gateway stopped")
	return lastErr
}

// buildHandler constructs the full HTTP handler chain: route table → proxy.
func (gw *Gateway) buildHandler() http.Handler {
	return gw.table.BuildHandler(func(route routing.Route) http.Handler {
		// Static file serving feature
		if strings.HasPrefix(route.Upstream, "file://") {
			dirPath := strings.TrimPrefix(route.Upstream, "file://")

			cleanPath := route.Path
			if strings.HasSuffix(cleanPath, "/*") {
				cleanPath = strings.TrimSuffix(cleanPath, "/*")
			}
			if strings.HasSuffix(cleanPath, "/") && cleanPath != "/" {
				cleanPath = strings.TrimSuffix(cleanPath, "/")
			}

			fs := http.FileServer(http.Dir(dirPath))
			if route.StripPrefix && cleanPath != "/" && cleanPath != "" {
				return http.StripPrefix(cleanPath, fs)
			}
			return fs
		}

		// FastCGI proxy feature
		if strings.HasPrefix(route.Upstream, "fastcgi://") || strings.HasPrefix(route.Upstream, "fcgi://") {
			target := route.Upstream
			if strings.HasPrefix(target, "fastcgi://") {
				target = strings.TrimPrefix(target, "fastcgi://")
			} else {
				target = strings.TrimPrefix(target, "fcgi://")
			}

			var network, address, scriptFilename string
			if strings.HasPrefix(target, "unix:") {
				target = strings.TrimPrefix(target, "unix:")
				parts := strings.SplitN(target, "@", 2)
				network = "unix"
				address = parts[0]
				if len(parts) > 1 {
					scriptFilename = parts[1]
				}
			} else {
				idx := strings.Index(target, "/")
				network = "tcp"
				if idx != -1 {
					address = target[:idx]
					scriptFilename = target[idx:]
				} else {
					address = target
					scriptFilename = ""
				}
			}
			return proxy.NewFastCGIProxy(network, address, scriptFilename)
		}

		serviceID := route.Upstream
		if strings.HasPrefix(serviceID, "service://") {
			serviceID = strings.TrimPrefix(serviceID, "service://")
		}

		gw.mu.Lock()
		_, isService := gw.serviceProxies[serviceID]
		gw.mu.Unlock()

		var handler http.Handler
		if isService {
			handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				svc, err := gw.discoveryProvider.Discover(r.Context(), serviceID)
				if err != nil || svc == nil {
					gw.logger.Error("service discovery failed or service not found", "service_id", serviceID, "error", err)
					http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
					return
				}

				endpoint := gw.loadBalancer.Select(svc)
				if endpoint == nil {
					gw.logger.Error("no healthy endpoints available for service", "service_id", serviceID)
					http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
					return
				}

				gw.logger.Info("load balancer selected endpoint", "service_id", serviceID, "endpoint", fmt.Sprintf("%s:%d", endpoint.Address, endpoint.Port), "strategy", svc.LoadBalancer)

				epKey := fmt.Sprintf("%s:%d", endpoint.Address, endpoint.Port)
				gw.mu.Lock()
				proxyHandler, exists := gw.serviceProxies[serviceID][epKey]
				gw.mu.Unlock()

				if !exists {
					gw.logger.Error("proxy handler not found for service endpoint", "service_id", serviceID, "endpoint", epKey)
					http.Error(w, "Bad Gateway", http.StatusBadGateway)
					return
				}

				gw.loadBalancer.IncConn(epKey)
				defer gw.loadBalancer.DecConn(epKey)

				r = r.WithContext(context.WithValue(r.Context(), proxy.ManageRedirectsKey, route.ManageRedirects))
				r = r.WithContext(context.WithValue(r.Context(), proxy.TargetNodeKey, epKey))
				proxyHandler.ServeHTTP(w, r)
			})
		} else {
			opts := []proxy.Option{
				proxy.WithLogger(gw.logger),
				proxy.WithManageRedirects(route.ManageRedirects),
			}
			if route.TimeoutMs > 0 {
				opts = append(opts, proxy.WithTimeout(route.TimeoutMs))
			}

			rp, err := proxy.New(route.Upstream, opts...)
			if err != nil {
				gw.logger.Error("failed to create proxy for route",
					"route_id", route.ID,
					"upstream", route.Upstream,
					"error", err,
				)
				// Return a handler that returns 502 for this broken route.
				handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					http.Error(w, "Bad Gateway: upstream misconfigured", http.StatusBadGateway)
				})
			} else {
				handler = rp
			}
		}

		if route.RateLimitRPS > 0 {
			burst := route.RateLimitBurst
			if burst <= 0 {
				burst = route.RateLimitRPS
			}
			rl := ratelimit.New(route.RateLimitRPS, burst)
			rl.SetTrustProxy(gw.configMgr.Get().Features.RateLimit.TrustProxy)
			handler = rl.Handle(handler)
		}

		return handler
	})
}
