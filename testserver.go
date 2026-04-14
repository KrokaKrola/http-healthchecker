package main

import (
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"time"
)

func startTestServer() ([]*httptest.Server, []Endpoint) {
	healthy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(10+rand.IntN(40)) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(1000+rand.IntN(2000)) * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(50+rand.IntN(150)) * time.Millisecond)
		if rand.IntN(2) == 0 {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("error"))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("unavailable"))
	}))

	servers := []*httptest.Server{healthy, slow, flaky, down}
	endpoints := []Endpoint{
		{Name: "healthy", URL: healthy.URL},
		{Name: "slow", URL: slow.URL},
		{Name: "flaky", URL: flaky.URL},
		{Name: "down", URL: down.URL},
	}

	return servers, endpoints
}
