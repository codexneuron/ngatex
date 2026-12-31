package config

// Defaults returns a Config with sensible built-in default values.
// These are the lowest priority in the config resolution chain.
func Defaults() Config {
	return Config{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			AdminPort:       0, // 0 = serve admin on same port under /_admin/
			GracefulTimeout: 30,
		},
		Database: DatabaseConfig{
			Driver: "sqlite",
			DSN:    "ngatex.db",
		},
		Cache: CacheConfig{
			Driver: "memory",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
		TLS: TLSConfig{
			Enabled: false,
		},
		Discovery: DiscoveryConfig{
			Driver: "static",
		},
		Features: FeaturesConfig{
			RateLimit: RateLimitConfig{
				Enabled:           false,
				RequestsPerSecond: 100,
				Burst:             200,
			},
			CircuitBreaker: CircuitBreakerConfig{
				Enabled:   false,
				Threshold: 5,
				Timeout:   "30s",
			},
			Retry: RetryConfig{
				Enabled:    false,
				MaxRetries: 3,
				Backoff:    "exponential",
			},
			Timeout: TimeoutConfig{
				Enabled:   true,
				DefaultMs: 30000, // 30 seconds
			},
			CORS: CORSConfig{
				Enabled:        false,
				AllowedOrigins: []string{"*"},
				AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
				AllowedHeaders: []string{"Content-Type", "Authorization"},
				MaxAge:         86400,
			},
			Compression: CompressionConfig{
				Enabled:   false,
				MinLength: 1024,
			},
			Transform: TransformConfig{
				Enabled: false,
			},
		},
		Auth: AuthConfig{
			APIKey: APIKeyAuthConfig{
				HeaderName: "X-API-Key",
			},
		},
	}
}
