package main

import (
	"log"
	"time"
)

type HealthReporter interface {
	Report(result PingResult, stats ServiceStatus)
}

type ConsoleReporter struct{}

func NewConsoleReporter() *ConsoleReporter {
	return &ConsoleReporter{}
}

func (cr *ConsoleReporter) Report(result PingResult, stats ServiceStatus) {
	if !result.Success {
		log.Printf("[Alert] Service '%s' is DOWN: %v", result.Service.Name, result.Error)
		return
	}

	if result.ResponseTime > SlowThreshold {
		log.Printf("[Alert] Service '%s' is SLOW: %v response time", result.Service.Name, result.ResponseTime.Round(time.Millisecond))
		return
	}

	if !stats.WasUp {
		log.Printf("[Recovery] Service '%s' is back online", result.Service.Name)
	}
}
