package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Service struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Config struct {
	Services          []Service `json:"services"`
	CheckIntervalSecs int       `json:"check_interval_seconds"`
	SlowThresholdMs   int       `json:"slow_threshold_ms"`
}

var (
	CheckInterval time.Duration
	SlowThreshold time.Duration
)

func loadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read config file: %w", err)
	}

	var cfg Config

	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return nil, fmt.Errorf("could not parse config json: %w", err)
	}

	CheckInterval = time.Duration(cfg.CheckIntervalSecs) * time.Second
	SlowThreshold = time.Duration(cfg.SlowThresholdMs) * time.Millisecond

	return &cfg, nil
}
