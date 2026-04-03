package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHandler_MissingReturnHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	handler(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}

func TestHandler_InvalidReturnHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("return", "not-a-url")
	rr := httptest.NewRecorder()

	handler(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusBadRequest)
	}
}

func TestHandler_ProxyAndDelay(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-POS-Delay-Applied") != "true" {
			t.Errorf("expected X-POS-Delay-Applied header to be true")
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("backend success"))
	}))
	defer backend.Close()

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("return", backend.URL)
	req.Header.Set("delay", "100") // 100ms
	rr := httptest.NewRecorder()

	start := time.Now()
	handler(rr, req)
	duration := time.Since(start)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if duration < 100*time.Millisecond {
		t.Errorf("handler did not delay long enough: got %v want >= 100ms", duration)
	}

	if rr.Body.String() != "backend success" {
		t.Errorf("handler proxy returned unexpected body: got %v want %v", rr.Body.String(), "backend success")
	}
}

func TestHandler_DelayCapped(t *testing.T) {
	oldMax := maxDelayMs
	maxDelayMs = 50 // artificially low for test
	defer func() { maxDelayMs = oldMax }()

	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("return", backend.URL)
	req.Header.Set("delay", "1000") // Should be capped at 50ms
	rr := httptest.NewRecorder()

	start := time.Now()
	handler(rr, req)
	duration := time.Since(start)

	if duration < 50*time.Millisecond || duration > 100*time.Millisecond {
		t.Errorf("handler delay was not properly capped: got %v", duration)
	}
}

func TestHandler_NegativeDelay(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("return", backend.URL)
	req.Header.Set("delay", "-10") // Invalid, should default to 0
	rr := httptest.NewRecorder()

	start := time.Now()
	handler(rr, req)
	duration := time.Since(start)

	if duration > 50*time.Millisecond { // Should be negligible delay
		t.Errorf("handler delayed too long for negative delay: got %v", duration)
	}
}
