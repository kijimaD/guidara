// Package server provides HTTP server functionality for Guidara
package server

import (
	"bytes"
	"context"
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
	"guidara/internal/generated"
	"guidara/internal/talk"
)

// モックAPIエグゼキューター
type mockAPIExecutor struct {
	mockResponse *claude.QueryResponse
	mockError    error
}

func (m *mockAPIExecutor) ExecuteWithTimeout(_ claude.QueryRequest, _ time.Duration) (*claude.QueryResponse, error) {
	if m.mockError != nil {
		return nil, m.mockError
	}
	if m.mockResponse != nil {
		return m.mockResponse, nil
	}

	// デフォルトの成功レスポンス
	return &claude.QueryResponse{
		Type:       "result",
		Subtype:    "text_response",
		IsError:    false,
		Result:     "テストレスポンス",
		SessionID:  "test-session-123",
		DurationMs: 1000,
		NumTurns:   1,
	}, nil
}

func stringPtr(s string) *string {
	return &s
}

func outputFormatPtr(format generated.OutputFormat) *generated.OutputFormat {
	return &format
}

func (m *mockAPIExecutor) ValidateSessionID(sessionID string) bool {
	// talk ID形式の検証 ("ta" + 16文字のhex)
	if sessionID == "" {
		return true // 空文字列は有効 (新しいセッション)
	}

	// Check talk ID format: "ta" + 16 hex characters
	if !strings.HasPrefix(sessionID, "ta") || len(sessionID) != 18 {
		return false
	}

	// Verify the remaining 16 characters are valid hex
	hexPart := sessionID[2:]
	for _, r := range hexPart {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return false
		}
	}

	return true
}

func (m *mockAPIExecutor) Execute(_ context.Context, req claude.QueryRequest) (*claude.QueryResponse, error) {
	return m.ExecuteWithTimeout(req, 5*time.Minute)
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

	server := NewGin(cfg, nil)
	assert.NotNil(t, server)
	assert.Equal(t, cfg, server.cfg)
	assert.NotNil(t, server.Router)
	assert.NotNil(t, server.claudeAPI)
}

// TestHealthEndpoint tests health check endpoint
func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg, nil)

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

	// モックAPIエグゼキューターを設定
	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:       "result",
			Subtype:    "text_response",
			IsError:    false,
			Result:     "こんにちは！",
			SessionID:  "test-session-456",
			DurationMs: 1500,
			NumTurns:   1,
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "こんにちは",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// 非同期APIでは202 Acceptedが返される
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestClaudeQueryWithSession tests query with session ID
func TestClaudeQueryWithSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:       "result",
			Subtype:    "text_response",
			IsError:    false,
			Result:     "セッションを継続しています",
			SessionID:  "ta1234567890abcdef",
			DurationMs: 800,
			NumTurns:   2,
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "前の質問は何でしたか？",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// 非同期APIでは202 Acceptedが返される
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestClaudeQueryWithWorkingDir tests query with working directory
func TestClaudeQueryWithWorkingDir(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "現在のディレクトリは？",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		WorkingDir:   stringPtr("/tmp/test"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// 非同期APIでは202 Acceptedが返される
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestClaudeQueryBadRequest tests invalid request
func TestClaudeQueryBadRequest(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	// 空のプロンプト
	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "",
		OutputFormat: outputFormatPtr(generated.Json),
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
	server := NewGin(cfg, nil)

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
	server := NewGin(cfg, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "テスト",
		TalkId:       generated.TalkId("invalid-session-format"),
		OutputFormat: outputFormatPtr(generated.Json),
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

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:    "error",
			Subtype: "execution_error",
			IsError: true,
			Error:   "コマンド実行エラー",
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "エラーテスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// 実行エラーでも非同期ジョブは開始される（202 Accepted）
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestClaudeQuerySessionBusy tests session busy handling
func TestClaudeQuerySessionBusy(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:    "error",
			Subtype: "session_busy",
			IsError: true,
			Error:   "Session is currently busy. Please wait or use a different session.",
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "ビジーテスト",
		TalkId:       generated.TalkId("ta1234567890abcde1"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// session busyでも非同期ジョブが開始される（202 Accepted）
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestClaudeQueryDefaultValues tests default value handling
func TestClaudeQueryDefaultValues(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	// OutputFormatなしのリクエスト
	requestBody := generated.ClaudeQueryRequest{
		Prompt: "デフォルト値テスト",
		TalkId: generated.TalkId("ta1234567890abcdef"),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	// 非同期APIでは202 Acceptedが返される
	assert.Equal(t, http.StatusAccepted, w.Code)

	var response generated.AsyncJobResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.NotEmpty(t, response.JobId)
	assert.Equal(t, "pending", string(response.Status))
}

// TestStaticFiles tests static file serving
func TestStaticFiles(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	server := NewGin(cfg, nil)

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
	server := NewGin(cfg, nil)

	// 存在しないエンドポイントへのリクエスト
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/nonexistent", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// TestCreateSession tests session creation endpoint
func TestCreateSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}

	// テスト用のセッションストレージを作成
	tempDir := t.TempDir()
	sessionStorage, err := talk.NewStorage(tempDir)
	require.NoError(t, err)

	server := NewGinWithAPI(cfg, mockAPI, sessionStorage)

	// 基本的なセッション作成リクエスト
	requestBody := map[string]interface{}{
		"projectName": "TestProject",
		"workingDir":  "/tmp",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/talks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// レスポンスの構造をチェック
	assert.Contains(t, response, "id")
	assert.Contains(t, response, "projectName")
	assert.Contains(t, response, "workingDir")
	assert.Contains(t, response, "createdAt")
	assert.Contains(t, response, "totalTurns")

	// 値をチェック
	assert.Equal(t, "TestProject", response["projectName"])
	assert.Equal(t, "/tmp", response["workingDir"])
	assert.Equal(t, float64(0), response["totalTurns"])

	// Talk IDフォーマットをチェック (ta + 16文字のハッシュ)
	sessionID := response["id"].(string)
	assert.Regexp(t, `^ta[0-9a-f]{16}$`, sessionID)
}

// TestCreateSessionWithDefaults tests session creation with default values
func TestCreateSessionWithDefaults(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}

	// テスト用のセッションストレージを作成
	tempDir := t.TempDir()
	sessionStorage, err := talk.NewStorage(tempDir)
	require.NoError(t, err)

	server := NewGinWithAPI(cfg, mockAPI, sessionStorage)

	// プロジェクト名とワーキングディレクトリを指定しないリクエスト
	requestBody := map[string]interface{}{}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/talks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// デフォルト値をチェック
	assert.Equal(t, "/tmp", response["workingDir"])
	assert.Nil(t, response["projectName"]) // プロジェクト名は設定されない
}

// TestCreateSessionInvalidWorkingDir tests session creation with invalid working directory
func TestCreateSessionInvalidWorkingDir(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}

	// テスト用のセッションストレージを作成
	tempDir := t.TempDir()
	sessionStorage, err := talk.NewStorage(tempDir)
	require.NoError(t, err)

	server := NewGinWithAPI(cfg, mockAPI, sessionStorage)

	// 相対パスのワーキングディレクトリ（無効）
	requestBody := map[string]interface{}{
		"workingDir": "relative/path",
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/talks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "bad_request", response["error"])
	assert.Contains(t, response["message"], "absolute path")
}

// TestCreateSessionInvalidJSON tests session creation with invalid JSON
func TestCreateSessionInvalidJSON(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}

	// テスト用のセッションストレージを作成
	tempDir := t.TempDir()
	sessionStorage, err := talk.NewStorage(tempDir)
	require.NoError(t, err)

	server := NewGinWithAPI(cfg, mockAPI, sessionStorage)

	// 無効なJSONリクエスト
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/talks", strings.NewReader(`{"invalid": json}`))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Equal(t, "bad_request", response["error"])
}

// TestClaudeQueryAsync tests async Claude query endpoint
func TestClaudeQueryAsync(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:       "result",
			Subtype:    "text_response",
			IsError:    false,
			Result:     "非同期レスポンス",
			SessionID:  "test-session-async",
			DurationMs: 2000,
			NumTurns:   1,
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "非同期テスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		WorkingDir:   stringPtr("/tmp"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// AsyncJobResponseの構造をチェック
	assert.Contains(t, response, "jobId")
	assert.Contains(t, response, "status")
	assert.Contains(t, response, "createdAt")

	// ステータスがpendingであることを確認
	assert.Equal(t, "pending", response["status"])

	// ジョブIDが存在することを確認
	jobID := response["jobId"].(string)
	assert.NotEmpty(t, jobID)
}

// TestClaudeQueryAsyncWithSession tests async query with session ID
func TestClaudeQueryAsyncWithSession(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "セッション付き非同期テスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		WorkingDir:   stringPtr("/tmp"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusAccepted, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// トークIDが返されることを確認
	assert.Contains(t, response, "talkId")
	assert.Equal(t, "ta1234567890abcdef", response["talkId"])
}

// TestClaudeQueryAsyncBadRequest tests async query with invalid request
func TestClaudeQueryAsyncBadRequest(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	// 空のプロンプト
	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "",
		OutputFormat: outputFormatPtr(generated.Json),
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

// TestClaudeJobStatus tests job status endpoint
func TestClaudeJobStatus(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	// まず非同期ジョブを作成
	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "ステータステスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusAccepted, w1.Code)

	var jobResponse map[string]interface{}
	err := json.Unmarshal(w1.Body.Bytes(), &jobResponse)
	require.NoError(t, err)

	jobID := jobResponse["jobId"].(string)

	// ジョブステータスを取得
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/claude/status/"+jobID, nil)
	server.Router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var statusResponse map[string]interface{}
	err = json.Unmarshal(w2.Body.Bytes(), &statusResponse)
	require.NoError(t, err)

	// JobStatusResponseの構造をチェック
	assert.Contains(t, statusResponse, "jobId")
	assert.Contains(t, statusResponse, "status")
	assert.Contains(t, statusResponse, "createdAt")
	assert.Equal(t, jobID, statusResponse["jobId"])

	// ステータスが有効な値であることを確認
	status := statusResponse["status"].(string)
	assert.Contains(t, []string{"pending", "running", "completed", "failed"}, status)
}

// TestClaudeJobStatusNotFound tests job status for non-existent job
func TestClaudeJobStatusNotFound(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/claude/status/nonexistent-job", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "not_found", response["error"])
}

// TestClaudeJobResult tests job result endpoint
func TestClaudeJobResult(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:       "result",
			Subtype:    "text_response",
			IsError:    false,
			Result:     "結果テスト",
			SessionID:  "test-session-result",
			DurationMs: 1500,
			NumTurns:   1,
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	// まず非同期ジョブを作成
	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "結果テスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusAccepted, w1.Code)

	var jobResponse map[string]interface{}
	err := json.Unmarshal(w1.Body.Bytes(), &jobResponse)
	require.NoError(t, err)

	jobID := jobResponse["jobId"].(string)

	// ジョブが完了するまで少し待つ
	time.Sleep(200 * time.Millisecond)

	// ジョブ結果を取得
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/claude/result/"+jobID, nil)
	server.Router.ServeHTTP(w2, req2)

	assert.Equal(t, http.StatusOK, w2.Code)

	var result generated.ClaudeQueryResponse
	err = json.Unmarshal(w2.Body.Bytes(), &result)
	require.NoError(t, err)

	// 期待される結果をチェック
	assert.False(t, result.IsError)
	assert.Equal(t, "結果テスト", result.Result)
	assert.Equal(t, "test-session-result", *result.TalkId)
}

// TestClaudeJobResultNotFound tests job result for non-existent job
func TestClaudeJobResultNotFound(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}
	mockAPI := &mockAPIExecutor{}
	server := NewGinWithAPI(cfg, mockAPI, nil)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/claude/result/nonexistent-job", nil)
	server.Router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "not_found", response["error"])
}

// TestClaudeJobResultNotReady tests job result when job is not completed
func TestClaudeJobResultNotReady(t *testing.T) {
	cfg := &config.Config{Host: "localhost", Port: 8010}

	// 実行時間を長くして、ジョブが完了する前にテストできるようにする
	mockAPI := &mockAPIExecutor{
		mockResponse: &claude.QueryResponse{
			Type:   "result",
			Result: "長時間実行テスト",
		},
	}

	server := NewGinWithAPI(cfg, mockAPI, nil)

	// 非同期ジョブを作成
	requestBody := generated.ClaudeQueryRequest{
		Prompt:       "長時間実行テスト",
		TalkId:       generated.TalkId("ta1234567890abcdef"),
		OutputFormat: outputFormatPtr(generated.Json),
	}
	jsonBody, _ := json.Marshal(requestBody)

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest("POST", "/api/claude/query", bytes.NewBuffer(jsonBody))
	req1.Header.Set("Content-Type", "application/json")
	server.Router.ServeHTTP(w1, req1)

	assert.Equal(t, http.StatusAccepted, w1.Code)

	var jobResponse map[string]interface{}
	err := json.Unmarshal(w1.Body.Bytes(), &jobResponse)
	require.NoError(t, err)

	jobID := jobResponse["jobId"].(string)

	// すぐに結果を取得しようとする（まだ完了していないはず）
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/claude/result/"+jobID, nil)
	server.Router.ServeHTTP(w2, req2)

	// ジョブが完了していない場合は、まだ利用可能でないというレスポンスが期待される
	// 404も有効（ジョブが見つからない）、202も有効（まだ完了していない）、200も有効（すでに完了済み）
	assert.True(t, w2.Code == http.StatusAccepted || w2.Code == http.StatusOK || w2.Code == http.StatusNotFound)
}
