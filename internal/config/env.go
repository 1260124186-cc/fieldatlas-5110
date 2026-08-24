package config

import (
	"fmt"
	"os"
	"strings"
)

func FromEnv(base Config) Config {
	if value := strings.TrimSpace(os.Getenv("FIELDATLAS_ADDR")); value != "" {
		base.Addr = value
	}
	return base
}
func IsLoopback(addr string) bool {
	return strings.HasPrefix(addr, "127.0.0.1:") || strings.HasPrefix(addr, "localhost:")
}
func NormalizeAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "127.0.0.1:8080"
	}
	return addr
}
func Merge(base Config, override Config) Config {
	out := base
	if override.Addr != "" {
		out.Addr = override.Addr
	}
	return out
}

func Validate(c Config) error {
	if strings.TrimSpace(c.Addr) == "" {
		return fmt.Errorf("address is required")
	}
	return nil
}

func WithDefault(c Config) Config {
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = "127.0.0.1:8080"
	}
	return c
}

func AddressParts(addr string) (string, string) {
	parts := strings.SplitN(addr, ":", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func IsValidPort(port string) bool {
	if port == "" {
		return false
	}
	for _, r := range port {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func DefaultConfig() Config { return Config{Addr: "127.0.0.1:8080"} }
