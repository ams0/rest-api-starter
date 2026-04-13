package hello

import (
	"context"
	"time"
)

// startTime records when the service started. It is written once in init()
// before any goroutines are created, so no synchronization is needed.
var startTime time.Time

func init() {
	startTime = time.Now()
}

// StatusResponse is the response type for the Status endpoint.
type StatusResponse struct {
	Service       string `json:"service"`
	Status        string `json:"status"`
	StartedAt     string `json:"started_at"`
	UptimeSeconds int64  `json:"uptime_seconds"`
}

// HealthResponse is the response type for the Healthz endpoint.
type HealthResponse struct {
	Healthy bool   `json:"healthy"`
	Message string `json:"message"`
}

// Status returns the current state of the application.
//
//encore:api public path=/status
func Status(ctx context.Context) (*StatusResponse, error) {
	return &StatusResponse{
		Service:       "hello",
		Status:        "running",
		StartedAt:     startTime.UTC().Format(time.RFC3339),
		UptimeSeconds: int64(time.Since(startTime).Seconds()),
	}, nil
}

// Healthz returns the health of the application.
//
//encore:api public path=/healthz
func Healthz(ctx context.Context) (*HealthResponse, error) {
	return &HealthResponse{
		Healthy: true,
		Message: "Service is healthy",
	}, nil
}
