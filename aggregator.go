package main

import (
	"log"
	"sync"
)

type ServiceStatus struct {
	WasUp        bool
	SuccessCount int
	FailureCount int
}

type Aggregator struct {
	mu      sync.Mutex
	stats   map[string]ServiceStatus
	results chan PingResult
}

func NewAggregator(results chan PingResult) *Aggregator {
	return &Aggregator{
		stats:   make(map[string]ServiceStatus),
		results: results,
	}
}

func (a *Aggregator) StartProcessing(reporter HealthReporter) {
	log.Println("Aggregator started,waiting for results...")
	for result := range a.results {
		status := a.processResult(result)
		reporter.Report(result, status)
	}
	log.Println("Aggregator shutting down.")
}

func (a *Aggregator) processResult(result PingResult) ServiceStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	status, ok := a.stats[result.Service.Name]

	if !ok {
		status = ServiceStatus{WasUp: true}
	}

	if result.Success {
		status.SuccessCount++
	} else {
		status.FailureCount++
	}

	currentStatus := status
	status.WasUp = result.Success
	a.stats[result.Service.Name] = status
	return currentStatus
}
