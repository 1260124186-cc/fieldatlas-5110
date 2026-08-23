package config

import (
	"flag"
	"fmt"
)

type Config struct{ Addr string }

func Parse(args []string) (Config, error) {
	fs := flag.NewFlagSet("fieldatlas", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if *addr == "" {
		return Config{}, fmt.Errorf("addr is required")
	}
	return Config{Addr: *addr}, nil
}
