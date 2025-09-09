package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/config"
	"guidara/internal/session"
)

func TestNewGin(t *testing.T) {
	cfg := &config.Config{
		Host: "localhost",
		Port: 8010,
	}

	// Create memory storage and session manager
	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, nil, cfg)

	server := NewGin(cfg, sessionManager)
	assert.NotNil(t, server)
	assert.Equal(t, cfg, server.cfg)
	assert.NotNil(t, server.Router)
}

func TestGetSessions(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, nil, cfg)

	server := NewGin(cfg, sessionManager)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/sessions", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Empty(t, response)
}

func TestCreateSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, nil, cfg)

	server := NewGin(cfg, sessionManager)

	requestBody := map[string]interface{}{
		"displayName": "Test Session",
		"workingDir":  "/tmp/test",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/sessions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response session.Session
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.ID)
	assert.Equal(t, "Test Session", response.DisplayName)
}

func TestGetSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, nil, cfg)

	server := NewGin(cfg, sessionManager)

	// First create a session
	createReq := session.CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}
	sess, err := sessionManager.CreateSession(createReq)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/sessions/"+sess.ID, nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response session.Session
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, sess.ID, response.ID)
}

func TestDeleteSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	store := session.NewMemoryStore()
	sessionManager := session.NewManager(store, nil, cfg)

	server := NewGin(cfg, sessionManager)

	// First create a session
	createReq := session.CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}
	sess, err := sessionManager.CreateSession(createReq)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/sessions/"+sess.ID, nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func init() {
	gin.SetMode(gin.TestMode)
}
