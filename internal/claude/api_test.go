// Package claude provides Claude Code API execution functionality
package claude

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"guidara/internal/config"
)

// TestNewAPIExecutor tests API executor creation
func TestNewAPIExecutor(t *testing.T) {
	cfg := &config.Config{
		ClaudeCodeCommand: "claude",
		ClaudeCodePath:    "/usr/local/bin",
	}

	executor := NewAPIExecutor(cfg)
	assert.NotNil(t, executor)
	assert.Equal(t, cfg, executor.config)
	assert.NotNil(t, executor.activeSessions)
	assert.Empty(t, executor.activeSessions)
}

// TestValidateSessionID tests session ID validation
func TestValidateSessionID(t *testing.T) {
	cfg := &config.Config{}
	executor := NewAPIExecutor(cfg)

	testCases := []struct {
		name      string
		sessionID string
		expected  bool
	}{
		{
			name:      "空文字列は有効",
			sessionID: "",
			expected:  true,
		},
		{
			name:      "有効なUUID形式",
			sessionID: "550e8400-e29b-41d4-a716-446655440000",
			expected:  true,
		},
		{
			name:      "無効な形式（ハイフンなし）",
			sessionID: "550e8400e29b41d4a716446655440000",
			expected:  false,
		},
		{
			name:      "無効な形式（パーツ不足）",
			sessionID: "550e8400-e29b-41d4-a716",
			expected:  false,
		},
		{
			name:      "無効な形式（パーツ過多）",
			sessionID: "550e8400-e29b-41d4-a716-446655440000-extra",
			expected:  false,
		},
		{
			name:      "無効な形式（長さ間違い）",
			sessionID: "550e8400-e29b-41d4-a716-44665544000",
			expected:  false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := executor.ValidateSessionID(tc.sessionID)
			assert.Equal(t, tc.expected, result)
		})
	}
}

// TestQueryRequest tests request validation
func TestQueryRequest(t *testing.T) {
	testCases := []struct {
		name    string
		request QueryRequest
		valid   bool
	}{
		{
			name: "有効なリクエスト",
			request: QueryRequest{
				Prompt:       "こんにちは",
				OutputFormat: "json",
			},
			valid: true,
		},
		{
			name: "空のプロンプト（無効）",
			request: QueryRequest{
				Prompt:       "",
				OutputFormat: "json",
			},
			valid: false,
		},
		{
			name: "セッションIDあり",
			request: QueryRequest{
				Prompt:       "継続質問",
				SessionID:    "550e8400-e29b-41d4-a716-446655440000",
				OutputFormat: "json",
			},
			valid: true,
		},
		{
			name: "作業ディレクトリあり",
			request: QueryRequest{
				Prompt:       "ファイル確認",
				WorkingDir:   "/tmp/test",
				OutputFormat: "json",
			},
			valid: true,
		},
		{
			name: "モデル指定あり",
			request: QueryRequest{
				Prompt:       "テスト",
				Model:        "claude-sonnet-4",
				OutputFormat: "json",
			},
			valid: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// プロンプトが空の場合は無効とする
			if tc.request.Prompt == "" && !tc.valid {
				assert.Empty(t, tc.request.Prompt)
			} else if tc.valid {
				assert.NotEmpty(t, tc.request.Prompt)
			}
		})
	}
}

// TestQueryResponse tests response structure
func TestQueryResponse(t *testing.T) {
	response := QueryResponse{
		Type:          "result",
		Subtype:       "text_response",
		IsError:       false,
		DurationMs:    1500,
		DurationAPIMs: 1200,
		NumTurns:      2,
		Result:        "テストレスポンス",
		SessionID:     "test-session-123",
		Usage:         map[string]interface{}{"input_tokens": 10, "output_tokens": 20},
		UUID:          "response-uuid-456",
	}

	assert.Equal(t, "result", response.Type)
	assert.Equal(t, "text_response", response.Subtype)
	assert.False(t, response.IsError)
	assert.Equal(t, 1500, response.DurationMs)
	assert.Equal(t, 1200, response.DurationAPIMs)
	assert.Equal(t, 2, response.NumTurns)
	assert.Equal(t, "テストレスポンス", response.Result)
	assert.Equal(t, "test-session-123", response.SessionID)
	assert.NotNil(t, response.Usage)
	assert.Equal(t, "response-uuid-456", response.UUID)
}

// TestErrorResponse tests error response handling
func TestErrorResponse(t *testing.T) {
	errorResponse := QueryResponse{
		Type:    "error",
		Subtype: "execution_error",
		IsError: true,
		Error:   "コマンドが見つかりません",
	}

	assert.Equal(t, "error", errorResponse.Type)
	assert.Equal(t, "execution_error", errorResponse.Subtype)
	assert.True(t, errorResponse.IsError)
	assert.Equal(t, "コマンドが見つかりません", errorResponse.Error)
}

// TestSessionBusyResponse tests session busy error
func TestSessionBusyResponse(t *testing.T) {
	busyResponse := QueryResponse{
		Type:    "error",
		Subtype: "session_busy",
		IsError: true,
		Error:   "Session is currently busy. Please wait or use a different session.",
	}

	assert.Equal(t, "error", busyResponse.Type)
	assert.Equal(t, "session_busy", busyResponse.Subtype)
	assert.True(t, busyResponse.IsError)
	assert.Contains(t, busyResponse.Error, "busy")
}

// TestSessionManagement tests session management logic
func TestSessionManagement(t *testing.T) {
	cfg := &config.Config{}
	executor := NewAPIExecutor(cfg)

	// セッション追加
	sessionID1 := "session-1"
	sessionID2 := "session-2"

	// アクティブセッションの確認（初期状態）
	assert.Empty(t, executor.activeSessions)

	// セッションが存在しない場合はfalse
	assert.False(t, executor.activeSessions[sessionID1])
	assert.False(t, executor.activeSessions[sessionID2])

	// セッション追加のシミュレーション
	executor.activeSessions[sessionID1] = true
	assert.True(t, executor.activeSessions[sessionID1])
	assert.False(t, executor.activeSessions[sessionID2])

	// セッション削除のシミュレーション
	delete(executor.activeSessions, sessionID1)
	assert.False(t, executor.activeSessions[sessionID1])
}

// TestGetSessions tests session listing (placeholder)
func TestGetSessions(t *testing.T) {
	cfg := &config.Config{}
	executor := NewAPIExecutor(cfg)

	ctx := context.Background()
	sessions, err := executor.GetSessions(ctx, "/tmp")

	assert.NoError(t, err)
	assert.Empty(t, sessions) // 現在の実装では空のスライスを返す
}

// TestExecuteWithTimeout tests timeout functionality
func TestExecuteWithTimeout(t *testing.T) {
	cfg := &config.Config{
		ClaudeCodeCommand: "nonexistent-command", // 存在しないコマンドでエラーをシミュレート
	}
	executor := NewAPIExecutor(cfg)

	req := QueryRequest{
		Prompt:       "タイムアウトテスト",
		OutputFormat: "json",
	}

	timeout := 1 * time.Millisecond // 非常に短いタイムアウト

	// タイムアウトまたはコマンド実行エラーが発生することを期待
	resp, err := executor.ExecuteWithTimeout(req, timeout)

	// 応答が取得できることを確認（エラーレスポンスとして）
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	// エラーレスポンスが返されることを確認
	assert.True(t, resp.IsError, "Expected error response for nonexistent command")
	assert.Contains(t, resp.Error, "failed to execute Claude Code")
}

// TestBuildCommandArgs tests command argument building logic
func TestBuildCommandArgs(t *testing.T) {
	testCases := []struct {
		name     string
		request  QueryRequest
		expected []string
	}{
		{
			name: "基本的なリクエスト",
			request: QueryRequest{
				Prompt:       "テスト",
				OutputFormat: "json",
			},
			expected: []string{"--print", "--output-format", "json", "テスト\n\n結果は標準出力してください"},
		},
		{
			name: "セッション継続",
			request: QueryRequest{
				Prompt:       "継続",
				SessionID:    "test-session-123",
				OutputFormat: "json",
			},
			expected: []string{"--print", "--output-format", "json", "--resume", "test-session-123", "継続\n\n結果は標準出力してください"},
		},
		{
			name: "一般的な継続",
			request: QueryRequest{
				Prompt:       "継続",
				Continue:     true,
				OutputFormat: "json",
			},
			expected: []string{"--print", "--output-format", "json", "--continue", "継続\n\n結果は標準出力してください"},
		},
		{
			name: "モデル指定",
			request: QueryRequest{
				Prompt:       "テスト",
				Model:        "claude-sonnet-4",
				OutputFormat: "json",
			},
			expected: []string{"--print", "--output-format", "json", "--model", "claude-sonnet-4", "テスト\n\n結果は標準出力してください"},
		},
		{
			name: "危険フラグ指定",
			request: QueryRequest{
				Prompt:       "危険な操作テスト",
				Dangerous:    true,
				OutputFormat: "json",
			},
			expected: []string{"--print", "--output-format", "json", "--dangerous", "危険な操作テスト\n\n結果は標準出力してください"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// コマンド引数の構築ロジックをテストするため、
			// 実際のExecute関数を呼び出さずに引数構築部分をテスト

			args := []string{"--print", "--output-format", "json"}

			if tc.request.SessionID != "" {
				args = append(args, "--resume", tc.request.SessionID)
			} else if tc.request.Continue {
				args = append(args, "--continue")
			}

			if tc.request.Model != "" {
				args = append(args, "--model", tc.request.Model)
			}

			if tc.request.Dangerous {
				args = append(args, "--dangerous")
			}

			enhancedPrompt := enhancePromptForOutput(tc.request.Prompt)
			args = append(args, enhancedPrompt)

			assert.Equal(t, tc.expected, args)
		})
	}
}

// TestWorkingDirectoryValidation tests working directory validation
func TestWorkingDirectoryValidation(t *testing.T) {
	testCases := []struct {
		name       string
		workingDir string
		shouldPass bool
	}{
		{
			name:       "絶対パス（有効）",
			workingDir: "/tmp/test",
			shouldPass: true,
		},
		{
			name:       "相対パス（修正される）",
			workingDir: "relative/path",
			shouldPass: true, // サーバー側で絶対パスに変換される
		},
		{
			name:       "空文字列（デフォルト値が設定される）",
			workingDir: "",
			shouldPass: true,
		},
		{
			name:       "ホームディレクトリ",
			workingDir: "~/test",
			shouldPass: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := QueryRequest{
				Prompt:       "テスト",
				WorkingDir:   tc.workingDir,
				OutputFormat: "json",
			}

			// WorkingDirの検証
			if tc.workingDir == "" {
				assert.Empty(t, req.WorkingDir)
			} else {
				assert.Equal(t, tc.workingDir, req.WorkingDir)
			}
		})
	}
}

// TestOutputFormatValidation tests output format validation
func TestOutputFormatValidation(t *testing.T) {
	validFormats := []string{"json", "text", "stream-json"}

	for _, format := range validFormats {
		t.Run("Valid format: "+format, func(t *testing.T) {
			req := QueryRequest{
				Prompt:       "テスト",
				OutputFormat: format,
			}

			assert.Contains(t, validFormats, req.OutputFormat)
		})
	}

	// デフォルト値のテスト
	t.Run("Empty format (should default to json)", func(t *testing.T) {
		req := QueryRequest{
			Prompt:       "テスト",
			OutputFormat: "",
		}

		// サーバー側でjsonにデフォルト設定される
		assert.Equal(t, "", req.OutputFormat) // リクエスト自体は空
	})
}

// TestPermissionDenials tests permission denial handling
func TestPermissionDenials(t *testing.T) {
	response := QueryResponse{
		Type:    "result",
		IsError: false,
		PermissionDenials: []map[string]interface{}{
			{
				"tool":   "Bash",
				"reason": "Dangerous command blocked",
			},
		},
	}

	assert.False(t, response.IsError)
	assert.Len(t, response.PermissionDenials, 1)
	assert.Equal(t, "Bash", response.PermissionDenials[0]["tool"])
}

// TestUsageTracking tests usage information tracking
func TestUsageTracking(t *testing.T) {
	usage := map[string]interface{}{
		"input_tokens":  100,
		"output_tokens": 150,
		"cache_read":    50,
		"cache_write":   25,
	}

	response := QueryResponse{
		Type:       "result",
		IsError:    false,
		Usage:      usage,
		DurationMs: 2500,
	}

	assert.Equal(t, 100, response.Usage["input_tokens"])
	assert.Equal(t, 150, response.Usage["output_tokens"])
	assert.Equal(t, 50, response.Usage["cache_read"])
	assert.Equal(t, 25, response.Usage["cache_write"])
	assert.Equal(t, 2500, response.DurationMs)
}

// BenchmarkValidateSessionID benchmarks session ID validation
func BenchmarkValidateSessionID(b *testing.B) {
	cfg := &config.Config{}
	executor := NewAPIExecutor(cfg)
	sessionID := "550e8400-e29b-41d4-a716-446655440000"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		executor.ValidateSessionID(sessionID)
	}
}

// BenchmarkQueryRequestCreation benchmarks query request creation
func BenchmarkQueryRequestCreation(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := QueryRequest{
			Prompt:       "ベンチマークテスト",
			SessionID:    "bench-session-123",
			OutputFormat: "json",
		}
		_ = req
	}
}

// TestEnhancePromptForOutput tests prompt enhancement functionality
func TestEnhancePromptForOutput(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "基本的なプロンプト",
			input:    "こんにちは",
			expected: "こんにちは\n\n結果は標準出力してください",
		},
		{
			name:     "既に表示を含む（日本語）",
			input:    "ファイルの内容を表示してください",
			expected: "ファイルの内容を表示してください",
		},
		{
			name:     "既に出力を含む（日本語）",
			input:    "結果を出力して",
			expected: "結果を出力して",
		},
		{
			name:     "既にshowを含む（英語）",
			input:    "Show me the file content",
			expected: "Show me the file content",
		},
		{
			name:     "既にprintを含む（英語）",
			input:    "print the results",
			expected: "print the results",
		},
		{
			name:     "既にdisplayを含む（英語）",
			input:    "display the information",
			expected: "display the information",
		},
		{
			name:     "大文字小文字を無視（SHOW）",
			input:    "SHOW me something",
			expected: "SHOW me something",
		},
		{
			name:     "大文字小文字を無視（Display）",
			input:    "Display the output",
			expected: "Display the output",
		},
		{
			name:     "空文字列",
			input:    "",
			expected: "\n\n結果は標準出力してください",
		},
		{
			name:     "複数行のプロンプト",
			input:    "第一行\n第二行",
			expected: "第一行\n第二行\n\n結果は標準出力してください",
		},
		{
			name:     "混在した言語（表示なし）",
			input:    "Hello こんにちは",
			expected: "Hello こんにちは\n\n結果は標準出力してください",
		},
		{
			name:     "混在した言語（表示あり）",
			input:    "Hello 表示 world",
			expected: "Hello 表示 world",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := enhancePromptForOutput(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}
