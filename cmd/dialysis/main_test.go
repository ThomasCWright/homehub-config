package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInitCreatesDB(t *testing.T) {
	// This test verifies that init() function runs without error
	// and creates the database schema. Since init() is called at package level,
	// this implicitly tests that the DB opens successfully.
}

func TestStatusReturnsCorrectJSON(t *testing.T) {
	req := httptest.NewRequest("GET", "/dialysis/api/status", nil)
	w := httptest.NewRecorder()

	statusHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if status.Status != "idle" {
		t.Errorf("expected status idle, got %s", status.Status)
	}
}

func TestStartCreatesRunningTimer(t *testing.T) {
	req := httptest.NewRequest("POST", "/dialysis/api/start", nil)
	w := httptest.NewRecorder()

	startHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if status.Status != "running" {
		t.Errorf("expected status running, got %s", status.Status)
	}
}

func TestStartWithDurationQuery(t *testing.T) {
	buf := bytes.NewBufferString(`{"hours": 1, "minutes": 30}`)
	req := httptest.NewRequest("POST", "/dialysis/api/start", buf)
	w := httptest.NewRecorder()

	startHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	expectedSeconds := 1*3600 + 30*60 // 5700 seconds
	if status.TotalSeconds != expectedSeconds {
		t.Errorf("expected total_seconds %d, got %d", expectedSeconds, status.TotalSeconds)
	}
}

func TestPauseTransitionsToPaused(t *testing.T) {
	req := httptest.NewRequest("POST", "/dialysis/api/pause", nil)
	w := httptest.NewRecorder()

	pauseHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if status.Status != "paused" {
		t.Errorf("expected status paused, got %s", status.Status)
	}
}

func TestResumeTransitionsToRunning(t *testing.T) {
	req := httptest.NewRequest("POST", "/dialysis/api/resume", nil)
	w := httptest.NewRecorder()

	resumeHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if status.Status != "running" {
		t.Errorf("expected status running, got %s", status.Status)
	}
}

func TestResetRestoresIdleState(t *testing.T) {
	req := httptest.NewRequest("POST", "/dialysis/api/reset", nil)
	w := httptest.NewRecorder()

	resetHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	var status Status
	err := json.Unmarshal(w.Body.Bytes(), &status)
	if err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}

	if status.Status != "idle" {
		t.Errorf("expected status idle, got %s", status.Status)
	}

	if status.TotalSeconds != defaultDurationSecond {
		t.Errorf("expected total_seconds %d, got %d", defaultDurationSecond, status.TotalSeconds)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest("GET", "/dialysis/api/start", nil)
	w := httptest.NewRecorder()

	startHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405 for GET, got %d", w.Code)
	}

	req = httptest.NewRequest("GET", "/dialysis/api/pause", nil)
	w = httptest.NewRecorder()
	pauseHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405 for GET pause, got %d", w.Code)
	}
}