package server

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestCalcEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := calcRequest{Record: recordInput{
		PlannedTime: 480, Downtime: 60, IdealCycle: 1, TotalCount: 400, GoodCount: 380,
	}}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/calc", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp oeeResult
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if math.Abs(resp.Availability-0.875) > 0.001 {
		t.Errorf("expected availability ~0.875, got %f", resp.Availability)
	}
	if resp.OEE <= 0 {
		t.Error("expected OEE > 0")
	}
}

func TestCalcEndpoint_ZeroPlanned(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	body := []byte(`{"record":{"planned_time":0}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/calc", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBatchEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := batchRequest{Records: []recordInput{
		{PlannedTime: 480, Downtime: 60, IdealCycle: 1, TotalCount: 400, GoodCount: 380},
		{PlannedTime: 480, Downtime: 30, IdealCycle: 1, TotalCount: 420, GoodCount: 400},
	}}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/batch", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp batchResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(resp.Results))
	}
	if resp.AverageOEE <= 0 {
		t.Error("expected average OEE > 0")
	}
}

func TestBatchEndpoint_Empty(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	body := []byte(`{"records":[]}`)
	req := httptest.NewRequest(http.MethodPost, "/api/batch", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	endpoints := []string{"/api/calc", "/api/batch"}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: expected 405, got %d", ep, rec.Code)
		}
	}
}
