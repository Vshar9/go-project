package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	log.Printf("Monitoring %d services every %v", len(cfg.Services), CheckInterval)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	resultsChan := make(chan PingResult, len(cfg.Services))

	checker := NewChecker()
	reporter := NewConsoleReporter()
	aggregator := NewAggregator(resultsChan)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		aggregator.StartProcessing(reporter)
	}()

	ticker := time.NewTicker(CheckInterval)
	defer ticker.Stop()

	log.Println("Running initial check...")
	performChecks(ctx, checker, cfg.Services, resultsChan)

Loop:
	for {
		select {
		case <-ticker.C:
			log.Println("Running periodic check...")
			performChecks(ctx, checker, cfg.Services, resultsChan)

		case <-sigChan:
			log.Println("Shutdown signal received, stopping...")
			cancel()
			break Loop

		case <-ctx.Done():
			break Loop
		}
	}

	log.Println("Waiting for aggregator to finish...")
	close(resultsChan)
	wg.Wait()

	log.Println("Health monitor shut down cleanly.")
}

func performChecks(ctx context.Context, checker *Checker, services []Service, resultsChan chan<- PingResult) {
	var wg sync.WaitGroup

	for _, service := range services {
		wg.Add(1)
		go func(s Service) {
			defer wg.Done()
			result := checker.Ping(s)
			select {
			case resultsChan <- result:
			case <-ctx.Done():
				return
			}
		}(service)
	}

	wg.Wait()
}
