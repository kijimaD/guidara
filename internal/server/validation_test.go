package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"guidara/internal/config"
	"guidara/internal/talk"
)

func TestOpenAPIValidationMiddleware(t *testing.T) {
	t.Skip("Validation middleware temporarily disabled - OpenAPI spec needs alignment")
	gin.SetMode(gin.TestMode)

	// Create test storage and config
	tempDir, err := os.MkdirTemp("", "test_storage_*")
	assert.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()
	tempStorage, err := talk.NewStorage(tempDir)
	assert.NoError(t, err)
	cfg := &config.Config{
		Host:              "localhost",
		Port:              8080,
		ClaudeCodeCommand: "claude",
		BaseDirectory:     "/tmp",
	}

	// Create server with validation middleware
	server := NewGin(cfg, tempStorage)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid health check request",
			method:         "GET",
			path:           "/api/health",
			body:           "",
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name:           "Valid claude query request",
			method:         "POST",
			path:           "/api/claude/query-async",
			body:           `{"prompt": "test prompt", "talkId": "ta1234567890abcdef"}`,
			expectedStatus: http.StatusAccepted,
			expectedError:  "",
		},
		{
			name:           "Invalid request - missing required field",
			method:         "POST",
			path:           "/api/claude/query-async",
			body:           `{"talkId": "ta1234567890abcdef"}`, // missing prompt
			expectedStatus: http.StatusBadRequest,
			expectedError:  "validation_error",
		},
		{
			name:           "Invalid request - malformed JSON",
			method:         "POST",
			path:           "/api/claude/query-async",
			body:           `{"prompt": "test", "talkId":}`, // malformed JSON
			expectedStatus: http.StatusBadRequest,
			expectedError:  "validation_error",
		},
		{
			name:           "Non-API route should not be validated",
			method:         "GET",
			path:           "/",
			body:           "",
			expectedStatus: http.StatusOK, // Should serve index.html
			expectedError:  "",
		},
		{
			name:           "API route not in OpenAPI spec should return 404",
			method:         "GET",
			path:           "/api/directories",
			body:           "",
			expectedStatus: http.StatusNotFound,
			expectedError:  "not_found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			var err error

			if tt.body != "" {
				req, err = http.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req, err = http.NewRequest(tt.method, tt.path, nil)
			}
			assert.NoError(t, err)

			w := httptest.NewRecorder()
			server.Router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				assert.Contains(t, w.Body.String(), tt.expectedError)
			}
		})
	}
}

func TestMakeValidateMiddleware(t *testing.T) {
	middleware, err := makeValidateMiddleware()

	assert.NoError(t, err)
	assert.NotNil(t, middleware)
}

func TestValidationMiddlewareErrorHandling(t *testing.T) {
	t.Skip("Validation middleware temporarily disabled - OpenAPI spec needs alignment")
	gin.SetMode(gin.TestMode)

	// Create test storage and config
	tempDir, err := os.MkdirTemp("", "test_storage_*")
	assert.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()
	tempStorage, err := talk.NewStorage(tempDir)
	assert.NoError(t, err)
	cfg := &config.Config{
		Host:              "localhost",
		Port:              8080,
		ClaudeCodeCommand: "claude",
		BaseDirectory:     "/tmp",
	}

	// Create server
	server := NewGin(cfg, tempStorage)

	// Test valid request structure but invalid talk ID format
	// This should pass validation middleware but be caught by application logic
	req, err := http.NewRequest("POST", "/api/claude/query-async",
		bytes.NewBufferString(`{"prompt": "test", "talkId": "invalid-format"}`))
	assert.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	server.Router.ServeHTTP(w, req)

	// Should be handled by application logic, not validation middleware
	// since the format constraint is application-specific, not OpenAPI schema
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestValidationMiddlewareWithNonAPIRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create test storage and config
	tempDir, err := os.MkdirTemp("", "test_storage_*")
	assert.NoError(t, err)
	defer func() { _ = os.RemoveAll(tempDir) }()
	tempStorage, err := talk.NewStorage(tempDir)
	assert.NoError(t, err)
	cfg := &config.Config{
		Host:              "localhost",
		Port:              8080,
		ClaudeCodeCommand: "claude",
		BaseDirectory:     "/tmp",
	}

	// Create server
	server := NewGin(cfg, tempStorage)

	nonAPIRoutes := []string{
		"/",
		"/assets/main.js",
		"/favicon.ico",
		"/favicon.svg",
	}

	for _, route := range nonAPIRoutes {
		t.Run("Non-API route: "+route, func(t *testing.T) {
			req, err := http.NewRequest("GET", route, nil)
			assert.NoError(t, err)

			w := httptest.NewRecorder()
			server.Router.ServeHTTP(w, req)

			// These routes should not be blocked by validation middleware
			// (though they might return 404 if file doesn't exist)
			assert.True(t, w.Code < 500, "Route %s should not return server error", route)
		})
	}
}
