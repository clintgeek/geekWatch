package metrics

import (
	"fmt"
	"net/http"
	"time"

	"github.com/geeksuite/geekWatch/internal/config"
	"github.com/geeksuite/geekWatch/internal/hub"
)

func StartHealthProbes(endpoints []config.EndpointConfig, eventHub *hub.Hub) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		for _, endpoint := range endpoints {
			go probe(endpoint, eventHub)
		}
	}
}

func probe(endpoint config.EndpointConfig, eventHub *hub.Hub) {
	start := time.Now()
	resp, err := http.Get(endpoint.Url)
	latency := time.Since(start)

	status := "UP"
	message := fmt.Sprintf("Health check for %s: OK (RTT: %v)", endpoint.Name, latency)
	
	if err != nil || resp.StatusCode >= 400 {
		status = "DOWN"
		message = fmt.Sprintf("Health check for %s: FAILED (%v)", endpoint.Name, err)
	} else {
		resp.Body.Close()
	}

	eventHub.EventStream <- hub.LogEvent{
		Source:    "system-monitor",
		Level:     status,
		Message:   message,
		Timestamp: time.Now(),
	}
}
