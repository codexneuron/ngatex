// Package discovery implements service discovery and health checking.
package discovery

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Endpoint represents a single upstream endpoint.
type Endpoint struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
	Healthy bool   `json:"healthy"`
	Weight  int    `json:"weight"`
}

// Service represents a discovered service with its endpoints.
type Service struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Endpoints    []Endpoint `json:"endpoints"`
	LoadBalancer string     `json:"load_balancer"` // round_robin, least_connections, random
}

// Provider defines the service discovery interface.
type Provider interface {
	// Name returns the provider name.
	Name() string

	// Discover resolves a service name to its endpoints.
	Discover(ctx context.Context, serviceName string) (*Service, error)

	// Close shuts down the provider.
	Close() error
}

// StaticProvider implements Provider with a static list of services.
type StaticProvider struct {
	mu       sync.RWMutex
	services map[string]*Service
}

// NewStaticProvider creates a new static discovery provider.
func NewStaticProvider() *StaticProvider {
	return &StaticProvider{
		services: make(map[string]*Service),
	}
}

func (s *StaticProvider) Name() string { return "static" }

// Register adds a service to the static registry.
func (s *StaticProvider) Register(svc *Service) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.services[svc.Name] = svc
}

func (s *StaticProvider) Discover(_ context.Context, serviceName string) (*Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	svc, ok := s.services[serviceName]
	if !ok {
		return nil, nil
	}
	return svc, nil
}

func (s *StaticProvider) Close() error { return nil }

// HealthChecker periodically probes service endpoints.
type HealthChecker struct {
	provider Provider
	interval time.Duration
	logger   *slog.Logger
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	services []string
}

// NewHealthChecker creates a health checker that probes the given services.
func NewHealthChecker(provider Provider, services []string, interval time.Duration, logger *slog.Logger) *HealthChecker {
	return &HealthChecker{
		provider: provider,
		interval: interval,
		logger:   logger,
		services: services,
	}
}

// Start begins periodic health checking.
func (hc *HealthChecker) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	hc.cancel = cancel
	hc.wg.Add(1)
	go hc.run(ctx)
}

// Stop halts the health checker.
func (hc *HealthChecker) Stop() {
	if hc.cancel != nil {
		hc.cancel()
	}
	hc.wg.Wait()
}

func (hc *HealthChecker) run(ctx context.Context) {
	defer hc.wg.Done()
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			hc.checkAll(ctx)
		}
	}
}

func (hc *HealthChecker) checkAll(ctx context.Context) {
	for _, name := range hc.services {
		svc, err := hc.provider.Discover(ctx, name)
		if err != nil || svc == nil {
			continue
		}
		for i := range svc.Endpoints {
			healthy := hc.probe(svc.Endpoints[i])
			svc.Endpoints[i].Healthy = healthy
		}
	}
}

func (hc *HealthChecker) probe(ep Endpoint) bool {
	client := &http.Client{Timeout: 5 * time.Second}
	url := "http://" + ep.Address
	if ep.Port != 0 {
		url = url + ":" + strconv.Itoa(ep.Port)
	}
	resp, err := client.Get(url + "/health")
	if err != nil {
		hc.logger.Debug("health probe failed", "endpoint", url, "error", err)
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode < 400
}

// LoadBalancer selects endpoints from a service using the configured strategy.
type LoadBalancer struct {
	mu          sync.Mutex
	counter     uint64
	activeConns map[string]int64
	randSource  *rand.Rand
}

// NewLoadBalancer creates a new load balancer.
func NewLoadBalancer() *LoadBalancer {
	return &LoadBalancer{
		activeConns: make(map[string]int64),
		randSource:  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// IncConn increments the active connection count for an endpoint.
func (lb *LoadBalancer) IncConn(key string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.activeConns[key]++
}

// DecConn decrements the active connection count for an endpoint.
func (lb *LoadBalancer) DecConn(key string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	if lb.activeConns[key] > 0 {
		lb.activeConns[key]--
	}
}

// Select picks an endpoint from the service using the specified strategy.
func (lb *LoadBalancer) Select(svc *Service) *Endpoint {
	healthyIndices := make([]int, 0)
	for i, ep := range svc.Endpoints {
		if ep.Healthy {
			healthyIndices = append(healthyIndices, i)
		}
	}
	if len(healthyIndices) == 0 {
		// Fallback: use all endpoints even if unhealthy.
		for i := range svc.Endpoints {
			healthyIndices = append(healthyIndices, i)
		}
	}
	if len(healthyIndices) == 0 {
		return nil
	}

	switch svc.LoadBalancer {
	case "random":
		lb.mu.Lock()
		idx := lb.randSource.Intn(len(healthyIndices))
		lb.mu.Unlock()
		return &svc.Endpoints[healthyIndices[idx]]

	case "weighted":
		lb.mu.Lock()
		defer lb.mu.Unlock()
		totalWeight := 0
		weights := make([]int, len(healthyIndices))
		for i, originalIdx := range healthyIndices {
			w := svc.Endpoints[originalIdx].Weight
			if w <= 0 {
				w = 1
			}
			weights[i] = w
			totalWeight += w
		}
		if totalWeight <= 0 {
			idx := lb.randSource.Intn(len(healthyIndices))
			return &svc.Endpoints[healthyIndices[idx]]
		}
		r := lb.randSource.Intn(totalWeight)
		for i, w := range weights {
			r -= w
			if r < 0 {
				return &svc.Endpoints[healthyIndices[i]]
			}
		}
		return &svc.Endpoints[healthyIndices[lb.randSource.Intn(len(healthyIndices))]]

	case "least_connections":
		lb.mu.Lock()
		defer lb.mu.Unlock()
		var minIdx int = -1
		minConn := int64(^uint64(0) >> 1) // Max int64
		for _, originalIdx := range healthyIndices {
			ep := &svc.Endpoints[originalIdx]
			epKey := fmt.Sprintf("%s:%d", ep.Address, ep.Port)
			conn := lb.activeConns[epKey]
			if conn < minConn {
				minConn = conn
				minIdx = originalIdx
			}
		}
		if minIdx == -1 {
			return nil
		}
		return &svc.Endpoints[minIdx]

	case "round_robin", "":
		lb.mu.Lock()
		idx := lb.counter % uint64(len(healthyIndices))
		lb.counter++
		lb.mu.Unlock()
		return &svc.Endpoints[healthyIndices[idx]]

	default:
		// Default to round robin.
		lb.mu.Lock()
		idx := lb.counter % uint64(len(healthyIndices))
		lb.counter++
		lb.mu.Unlock()
		return &svc.Endpoints[healthyIndices[idx]]
	}
}

// Compile-time interface check.
var _ Provider = (*StaticProvider)(nil)
