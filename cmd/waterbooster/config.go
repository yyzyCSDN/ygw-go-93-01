package main

import (
	"flag"
	"fmt"
	"os"
)

type Config struct {
	Addr string
	Dir  string
}

func parseConfig(args []string) (Config, error) {
	fs := flag.NewFlagSet("waterbooster", flag.ContinueOnError)
	cfg := Config{}
	fs.StringVar(&cfg.Addr, "addr", "127.0.0.1:8090", "listen address")
	fs.StringVar(&cfg.Dir, "dir", "./data", "data directory")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.Addr == "" {
		return Config{}, fmt.Errorf("addr must not be empty")
	}
	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		return Config{}, fmt.Errorf("create data dir: %w", err)
	}
	return cfg, nil
}
