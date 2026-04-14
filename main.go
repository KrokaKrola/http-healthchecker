package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"time"
)

func main() {
	interval := flag.Duration("interval", 5*time.Second, "check interval")
	timeout := flag.Duration("timeout", 2*time.Second, "per-request timeout")
	rps := flag.Int("rps", 10, "max requests per second")
	workers := flag.Int("workers", 4, "number of worker goroutines")
	flag.Parse()

	servers, endpoints := startTestServer()
	defer func() {
		for _, s := range servers {
			s.Close()
		}
	}()

	fmt.Println("Starting health checker...")
	fmt.Printf("Endpoints: %d | Interval: %s | Timeout: %s | RPS: %d | Workers: %d\n\n", len(endpoints), *interval, *timeout, *rps, *workers)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	goroutinesBefore := runtime.NumGoroutine()

	checker := NewHealthChecker(endpoints, *interval, *timeout, *rps, *workers)
	checker.Run(ctx)

	fmt.Println("\n\nShutting down...")
	// fmt.Println(checker.FinalReport())

	time.Sleep(100 * time.Millisecond)
	leaked := runtime.NumGoroutine() - goroutinesBefore
	if leaked > 1 {
		fmt.Printf("Warning: leaked %d goroutines\n", leaked)
	} else {
		fmt.Println("No goroutine leaks deteced")
	}
}
