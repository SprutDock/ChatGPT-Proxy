package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientTimeoutCoversSlowColdStart(t *testing.T) {
	if NewClient().timeout < 60*time.Second {
		t.Fatalf("request timeout is %s, want at least 60s", NewClient().timeout)
	}
}

func TestPostRetriesOnceAfterTimeout(t *testing.T) {
	var calls atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			<-release
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "issued"})
	}))
	defer server.Close()
	defer close(release)

	client := &Client{baseURL: server.URL, timeout: 100 * time.Millisecond}
	var result map[string]string
	err := client.post("/v1/renew", map[string]string{"request_id": "stable-id"}, nil, &result)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("got %d attempts, want 2", calls.Load())
	}
	if result["status"] != "issued" {
		t.Fatalf("got result %v", result)
	}
}

func TestPostDoesNotRetryHTTPError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := &Client{baseURL: server.URL, timeout: time.Second}
	var result map[string]string
	err := client.post("/v1/renew", map[string]string{"request_id": "stable-id"}, nil, &result)
	if err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("got error %v, want HTTP 503", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("got %d attempts, want 1", calls.Load())
	}
}
