package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"guidara/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGin(t *testing.T) {
	cfg := &config.Config{
		Host: "localhost",
		Port: 8080,
	}

	server := NewGin(cfg)
	assert.NotNil(t, server)
	assert.Equal(t, cfg, server.cfg)
	assert.NotNil(t, server.router)
}

func TestGetSessions(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/sessions", nil)
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response []interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Empty(t, response)
}

func TestCreateSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	requestBody := map[string]interface{}{
		"displayName": "Test Session",
		"workingDir":  "/tmp/test",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/sessions", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "session created", response["message"])
}

func TestGetSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/sessions/test-id", nil)
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "test-id", response["sessionId"])
}

func TestDeleteSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/sessions/test-id", nil)
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestSendInput(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	requestBody := map[string]interface{}{
		"data": "test input",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/sessions/test-id/input", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "input sent", response["message"])
}

func TestResizeTerminal(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8080}
	server := NewGin(cfg)

	requestBody := map[string]interface{}{
		"cols": 80,
		"rows": 24,
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/sessions/test-id/resize", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "resized", response["message"])
}

func init() {
	gin.SetMode(gin.TestMode)
}
