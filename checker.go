package main

import "time"

type Endpoint struct {
	Name string
	URL  string
}

type HealthChecker struct {
}

func NewHealthChecker(endpoints []Endpoint, interval, timeout time.Duration, rps, numWorkers int) *HealthChecker {
	panic("not implemented")
}
