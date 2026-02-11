package server

import "time"

// Config holds server configuration.
type Config struct {
	Host         string
	Port         int
	HostKeyPath  string
	TurnTimeout  time.Duration
	DisconnectTimeout time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		Host:              "0.0.0.0",
		Port:              23234,
		HostKeyPath:       ".ssh/host_key",
		TurnTimeout:       30 * time.Second,
		DisconnectTimeout: 2 * time.Minute,
	}
}
