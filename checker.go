package main

import (
	"fmt"
	"net/http"
	"time"
)

type PingResult struct {
	Service      Service
	Success      bool
	ResponseTime time.Duration
	Error        error
}

type Checker struct {
	httpClient *http.Client
}

func NewChecker() *Checker {
	return &Checker{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Checker) Ping(service Service) PingResult {
	start := time.Now()
	resp, err := c.httpClient.Get(service.URL)
	duration := time.Since(start)

	if err != nil {
		return PingResult{
			Service:      service,
			Success:      false,
			ResponseTime: duration,
			Error:        err,
		}
	}

	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return PingResult{
			Service:      service,
			Success:      false,
			ResponseTime: duration,
			Error:        fmt.Errorf("received non-2xx status: %d", resp.StatusCode),
		}
	}

	return PingResult{
		Service:      service,
		Success:      true,
		ResponseTime: duration,
		Error:        nil,
	}

}
