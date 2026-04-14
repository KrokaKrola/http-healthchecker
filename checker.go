package main

import (
	"context"
	"net/http"
	"sync"
	"time"
)

type Endpoint struct {
	Name string
	URL  string
}

type CheckResult struct {
	Endpoint   Endpoint
	StatusCode int
	Latency    time.Duration
	Err        error
	Timestamp  time.Time
}

type EndpointStatus struct {
	LastResult   CheckResult
	TotalChecks  int
	Failures     int
	TotalLatency time.Duration
}

type HealthChecker struct {
	endpoints  []Endpoint
	interval   time.Duration
	numWorkers int
	rps        int
	client     *http.Client
	limiter    struct{}

	mu       sync.RWMutex
	statuses map[string]*EndpointStatus
}

func NewHealthChecker(endpoints []Endpoint, interval, timeout time.Duration, rps, numWorkers int) *HealthChecker {
	return &HealthChecker{
		endpoints:  endpoints,
		interval:   interval,
		numWorkers: numWorkers,
		client: &http.Client{
			Timeout: timeout,
		},
		statuses: make(map[string]*EndpointStatus),
		rps:      rps,
	}
}

func (c *HealthChecker) Run(ctx context.Context) {
	timer := time.NewTicker(c.interval)
	defer timer.Stop()

	c.checkAll(ctx)
	startReporter(ctx, c, c.interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			c.checkAll(ctx)
		}
	}
}

func (c *HealthChecker) checkAll(ctx context.Context) {
	work := make(chan Endpoint, c.rps)
	results := make(chan CheckResult)

	var workWg sync.WaitGroup
	workWg.Go(func() {
		for _, e := range c.endpoints {
			select {
			case <-ctx.Done():
				return
			case work <- e:
			}
		}
	})

	var workersPoolWg sync.WaitGroup

	for range c.numWorkers {
		workersPoolWg.Go(func() {
			for w := range work {
				select {
				case <-ctx.Done():
					return
				default:
					res := c.checkOne(ctx, w)
					select {
					case <-ctx.Done():
						return
					case results <- res:
					}
				}
			}
		})
	}

	go func() {
		for res := range results {
			select {
			case <-ctx.Done():
				return
			default:
				c.mu.Lock()
				v, ok := c.statuses[res.Endpoint.Name]
				if !ok {
					es := &EndpointStatus{
						LastResult:   res,
						TotalChecks:  1,
						TotalLatency: res.Latency,
					}

					if res.Err != nil {
						es.Failures++
					}

					c.statuses[res.Endpoint.Name] = es
					c.mu.Unlock()
				} else {
					if res.Err != nil {
						v.Failures++
					}

					v.TotalChecks++
					v.TotalLatency += res.Latency
					v.LastResult = res

					c.statuses[res.Endpoint.Name] = v
					c.mu.Unlock()
				}
			}
		}
	}()

	go func() {
		workWg.Wait()
		close(work)
		workersPoolWg.Wait()
		close(results)
	}()
}

func (c *HealthChecker) checkOne(ctx context.Context, endpoint Endpoint) CheckResult {
	select {
	case <-ctx.Done():
		return CheckResult{}
	default:
		now := time.Now()
		res, err := c.client.Get(endpoint.URL)
		if err != nil {
			return CheckResult{
				Endpoint:  endpoint,
				Err:       err,
				Latency:   time.Since(now),
				Timestamp: now,
			}
		}

		defer res.Body.Close()

		return CheckResult{
			Endpoint:   endpoint,
			Latency:    time.Since(now),
			Timestamp:  now,
			StatusCode: res.StatusCode,
		}
	}
}

func (c *HealthChecker) FinalReport() string {
	panic("todo")
}
