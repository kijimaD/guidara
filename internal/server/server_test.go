// Package server provides HTTP server functionality for Guidara
package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/claude"
	"guidara/internal/config"
)

// モックAPIエグゼキューター
type mockAPIExecutor struct {
	mockResponse *claude.QueryResponse
	mockError    error
}

func (m *mockAPIExecutor) ExecuteWithTimeout(req claude.QueryRequest, timeout time.Duration) (*claude.QueryResponse, error) {
	if m.mockError != nil {
		return nil, m.mockError
	}
	if m.mockResponse != nil {
		return m.mockResponse, nil
	}

	// デフォルトの成功レスポンス
	return &claude.QueryResponse{
		Type:         "result",
		Subtype:      "text_response",
		IsError:      false,
		Result:       "テストレスポンス",
		SessionID:    "test-session-123",
		DurationMs:   1000,
		TotalCostUsd: 0.001,
		NumTurns:     1,
	}, nil
}

func (m *mockAPIExecutor) ValidateSessionID(sessionID string) bool {
	// 基本的なUUID形式の検証
	if sessionID == "" {
		return true
	}
	parts := strings.Split(sessionID, "-")
	return len(parts) == 5
}

func init() {
	gin.SetMode(gin.TestMode)
}

// TestNewGin tests server creation
func TestNewGin(t *testing.T) {
	cfg := &config.Config{
		Host: "localhost",
		Port: 8010,
	}

	server := NewGin(cfg)
	assert.NotNil(t, server)
	assert.Equal(t, cfg, server.cfg)
	assert.NotNil(t, server.Router)
	assert.NotNil(t, server.claudeAPI)
}

// TestHealthEndpoint tests health check endpoint
func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
	assert.Equal(t, "guidara", response["service"])
}

// TestClaudeQuerySuccess tests successful Claude query
func TestClaudeQuerySuccess(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	// モックAPIエグゼキューターを設定
	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:         "result",
			Subtype:      "text_response",
			IsError:      false,
			Result:       "こんにちは！",
			SessionID:    "test-session-456",
			DurationMs:   1500,
			TotalCostUsd: 0.002,
			NumTurns:     1,
		},
	}
	server.claudeAPI = mockAPI

	requestBody := claude.QueryRequest{
		Prompt:       "こんにちは",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.False(t, response.IsError)
	assert.Equal(t, "こんにちは！", response.Result)
	assert.Equal(t, "test-session-456", response.SessionID)
}

// TestClaudeQueryWithSession tests query with session ID
func TestClaudeQueryWithSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:         "result",
			Subtype:      "text_response",
			IsError:      false,
			Result:       "セッションを継続しています",
			SessionID:    "550e8400-e29b-41d4-a716-446655440000",
			DurationMs:   800,
			TotalCostUsd: 0.001,
			NumTurns:     2,
		},
	}
	server.claudeAPI = mockAPI

	requestBody := claude.QueryRequest{
		Prompt:       "前の質問は何でしたか？",
		SessionID:    "550e8400-e29b-41d4-a716-446655440000",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.False(t, response.IsError)
	assert.Equal(t, "セッションを継続しています", response.Result)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", response.SessionID)
}

// TestClaudeQueryWithWorkingDir tests query with working directory
func TestClaudeQueryWithWorkingDir(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	mockAPI := &mockAPIExecutor{}
	server.claudeAPI = mockAPI

	requestBody := claude.QueryRequest{
		Prompt:       "現在のディレクトリは？",
		WorkingDir:   "/tmp/test",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.False(t, response.IsError)
}

// TestClaudeQueryBadRequest tests invalid request
func TestClaudeQueryBadRequest(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	// 空のプロンプト
	requestBody := claude.QueryRequest{
		Prompt:       "",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "bad_request", response["error"])
}

// TestClaudeQueryInvalidJSON tests invalid JSON request
func TestClaudeQueryInvalidJSON(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	invalidJSON := `{"prompt": "test", "invalid": json}`

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", strings.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestClaudeQueryInvalidSessionID tests invalid session ID
func TestClaudeQueryInvalidSessionID(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	requestBody := claude.QueryRequest{
		Prompt:       "テスト",
		SessionID:    "invalid-session-format",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "bad_request", response["error"])
	assert.Contains(t, response["message"].(string), "invalid session ID format")
}

// TestClaudeQueryExecutionError tests execution error handling
func TestClaudeQueryExecutionError(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:    "error",
			Subtype: "execution_error",
			IsError: true,
			Error:   "コマンド実行エラー",
		},
	}
	server.claudeAPI = mockAPI

	requestBody := claude.QueryRequest{
		Prompt:       "エラーテスト",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.True(t, response.IsError)
	assert.Equal(t, "コマンド実行エラー", response.Error)
}

// TestClaudeQuerySessionBusy tests session busy handling
func TestClaudeQuerySessionBusy(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:    "error",
			Subtype: "session_busy",
			IsError: true,
			Error:   "Session is currently busy. Please wait or use a different session.",
		},
	}
	server.claudeAPI = mockAPI

	requestBody := claude.QueryRequest{
		Prompt:       "ビジーテスト",
		SessionID:    "550e8400-e29b-41d4-a716-446655440001",
		OutputFormat: "json",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.True(t, response.IsError)
	assert.Equal(t, "session_busy", response.Subtype)
}

// TestClaudeQueryDefaultValues tests default value handling
func TestClaudeQueryDefaultValues(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	mockAPI := &mockAPIExecutor{}
	server.claudeAPI = mockAPI

	// OutputFormatなしのリクエスト
	requestBody := claude.QueryRequest{
		Prompt: "デフォルト値テスト",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response claude.QueryResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.False(t, response.IsError)
}

// TestStaticFiles tests static file serving
func TestStaticFiles(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	// ルートパス（index.html）のテスト
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/", nil)
	server.Router.ServeHTTP(w, req)

	// ファイルが存在しない場合は404、存在する場合は200またはリダイレクト
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusNotFound || w.Code == http.StatusMovedPermanently)
}

// TestMiddleware tests that middleware is properly configured
func TestMiddleware(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg)

	// 存在しないエンドポイントへのリクエスト
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/nonexistent", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
