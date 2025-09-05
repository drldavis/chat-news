package config

import (
	"log/slog"
)

// CORSConfig manages allowed origins for both HTTP CORS and WebSocket connections
type CORSConfig struct {
	AllowedOrigins []string `json:"allowed_origins"`
}

// IsOriginAllowed checks if the given origin is in the allowed origins list
func (c *CORSConfig) IsOriginAllowed(origin string) bool {
	// Allow requests with no origin (same-origin requests)
	if origin == "" {
		return true
	}

	// Check against allowed origins list
	for _, allowedOrigin := range c.AllowedOrigins {
		if origin == allowedOrigin {
			return true
		}
	}

	// Log blocked origins for security monitoring
	slog.Warn("Origin blocked by CORS policy",
		"origin", origin,
		"allowed_origins", c.AllowedOrigins)

	return false
}

// NewCORSConfig creates a new CORS configuration with the provided origins
func NewCORSConfig(allowedOrigins []string) *CORSConfig {
	return &CORSConfig{
		AllowedOrigins: allowedOrigins,
	}
}