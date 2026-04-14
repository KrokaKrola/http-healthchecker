package main

import (
	"context"
	"fmt"
	"time"
)

func startReporter(ctx context.Context, checker *HealthChecker, interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				checker.mu.RLock()
				printTable(checker.statuses)
				checker.mu.RUnlock()
			}
		}
	}()
}

func printTable(statuses map[string]*EndpointStatus) {
	fmt.Print("\033[H\033[2J") // clear terminal
	fmt.Println("=== Health Check Dashboard ===")
	fmt.Printf("%-12s %-10s %-12s %-12s %-10s %-8s\n",
		"ENDPOINT", "STATUS", "LAST LAT", "AVG LAT", "UPTIME", "CHECKS")
	fmt.Println("----------------------------------------------------------------------")

	for name, s := range statuses {
		status := "UP"
		if s.LastResult.Err != nil {
			status = "TIMEOUT"
		} else if s.LastResult.StatusCode < 200 || s.LastResult.StatusCode >= 300 {
			status = "DOWN"
		}

		var avgLatency time.Duration
		if s.TotalChecks > 0 {
			avgLatency = s.TotalLatency / time.Duration(s.TotalChecks)
		}

		uptime := float64(0)
		if s.TotalChecks > 0 {
			uptime = float64(s.TotalChecks-s.Failures) / float64(s.TotalChecks) * 100
		}

		fmt.Printf("%-12s %-10s %-12s %-12s %6.1f%%  %5d\n",
			name, status,
			s.LastResult.Latency.Round(time.Millisecond),
			avgLatency.Round(time.Millisecond),
			uptime, s.TotalChecks)
	}
}
