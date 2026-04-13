package hello

import (
	"context"
	"testing"
)

func TestStatus(t *testing.T) {
	resp, err := Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Service != "hello" {
		t.Errorf("Status().Service = %q, want %q", resp.Service, "hello")
	}
	if resp.Status != "running" {
		t.Errorf("Status().Status = %q, want %q", resp.Status, "running")
	}
	if resp.UptimeSeconds < 0 {
		t.Errorf("Status().UptimeSeconds = %d, want >= 0", resp.UptimeSeconds)
	}
	if resp.StartedAt == "" {
		t.Error("Status().StartedAt is empty, want non-empty")
	}
}

func TestHealthz(t *testing.T) {
	resp, err := Healthz(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Healthy {
		t.Error("Healthz().Healthy = false, want true")
	}
	if resp.Message == "" {
		t.Error("Healthz().Message is empty, want non-empty")
	}
}
