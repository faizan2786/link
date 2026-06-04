package hlog

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRecordResponse(t *testing.T) {
	// Create a dummy handler that sleeps for a moment and writes a 201 Created status
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	})

	// Create a fake request and response recorder
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	// Call RecordResponse
	res := RecordResponse(testHandler, rr, req)

	// Verify the status code was captured correctly
	if res.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, res.StatusCode)
	}

	// Verify that the duration is reasonable (at least the 10ms we slept)
	if res.Duration < 10*time.Millisecond {
		t.Errorf("Expected duration >= 10ms, got %v", res.Duration)
	}
}
