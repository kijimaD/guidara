// Package integration provides integration tests for Guidara
//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/config"
	"guidara/internal/server"
	"guidara/internal/session"
)

func TestSessionAPIIntegration(t *testing.T) {
	// Setup
	store := session.NewMemoryStore()
	cfg := &config.Config{Host: "localhost", Port: 8010}
	sessionManager := session.NewManager(store, nil, cfg)
	srv := server.NewGin(cfg, sessionManager)

	// Test: Create session
	createReq := session.CreateSessionRequest{
		DisplayName: "Integration Test Session",
		WorkingDir:  "/tmp/integration-test",
	}

	reqBody, err := json.Marshal(createReq)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/sessions", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var createdSession session.Session
	err = json.Unmarshal(w.Body.Bytes(), &createdSession)
	require.NoError(t, err)
	assert.NotEmpty(t, createdSession.ID)
	assert.Equal(t, "Integration Test Session", createdSession.DisplayName)

	// Test: Get session
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", fmt.Sprintf("/api/sessions/%s", createdSession.ID), nil)
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var retrievedSession session.Session
	err = json.Unmarshal(w.Body.Bytes(), &retrievedSession)
	require.NoError(t, err)
	assert.Equal(t, createdSession.ID, retrievedSession.ID)

	// Test: List sessions
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/sessions", nil)
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var sessions []session.Session
	err = json.Unmarshal(w.Body.Bytes(), &sessions)
	require.NoError(t, err)
	assert.Len(t, sessions, 1)
	assert.Equal(t, createdSession.ID, sessions[0].ID)

	// Test: Send input
	inputReq := session.InputRequest{Data: "test command"}
	reqBody, err = json.Marshal(inputReq)
	require.NoError(t, err)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", fmt.Sprintf("/api/sessions/%s/input", createdSession.ID), bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Test: Resize terminal
	resizeReq := session.ResizeRequest{Cols: 120, Rows: 30}
	reqBody, err = json.Marshal(resizeReq)
	require.NoError(t, err)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", fmt.Sprintf("/api/sessions/%s/resize", createdSession.ID), bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Test: Delete session
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", fmt.Sprintf("/api/sessions/%s", createdSession.ID), nil)
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)

	// Verify session is deleted
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", fmt.Sprintf("/api/sessions/%s", createdSession.ID), nil)
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSessionAPIErrorHandling(t *testing.T) {
	// Setup
	store := session.NewMemoryStore()
	cfg := &config.Config{Host: "localhost", Port: 8010}
	sessionManager := session.NewManager(store, nil, cfg)
	srv := server.NewGin(cfg, sessionManager)

	// Test: Get non-existent session
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/sessions/non-existent", nil)
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var errorResponse map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Equal(t, "not_found", errorResponse["error"])

	// Test: Create session with invalid data
	invalidReq := map[string]interface{}{
		"displayName": "", // Required field empty
		"workingDir":  "", // Required field empty
	}

	reqBody, err := json.Marshal(invalidReq)
	require.NoError(t, err)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/sessions", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	srv.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	err = json.Unmarshal(w.Body.Bytes(), &errorResponse)
	require.NoError(t, err)
	assert.Equal(t, "bad_request", errorResponse["error"])
}
