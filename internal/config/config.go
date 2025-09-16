package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port int
}

func Load() *Config {
	port := getenvInt("PORT", 8080)
	return &Config{Port: port}
}

func (c *Config) PortString() string { return fmt.Sprintf("%d", c.Port) }

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return def
}
