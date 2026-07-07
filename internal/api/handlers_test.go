package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := Config{}
	server := NewServer(cfg)

	req, err := http.NewRequest("GET", "/api/v1/health", nil)
	assert.NoError(t, err)

	rr := httptest.NewRecorder()
	server.mux.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp Response
	err = json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)

	data, ok := resp.Data.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "ok", data["status"])
}

func TestExecutionsEndpoint(t *testing.T) {
	cfg := Config{}
	server := NewServer(cfg)

	// Inject a mock execution
	server.executionsMu.Lock()
	server.executions["mock-id"] = &ExecutionRecord{
		ID:        "mock-id",
		Type:      "capture",
		Status:    StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	server.executionsMu.Unlock()

	req, err := http.NewRequest("GET", "/api/v1/executions/mock-id", nil)
	assert.NoError(t, err)

	rr := httptest.NewRecorder()
	server.mux.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var resp Response
	err = json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)

	data, ok := resp.Data.(map[string]any)
	assert.True(t, ok)
	assert.Equal(t, "mock-id", data["id"])
	assert.Equal(t, string(StatusPending), data["status"])
}
