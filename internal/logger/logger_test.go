package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInit(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "logger_test")
	if err != nil {
		t.Fatalf("一時ディレクトリの作成に失敗: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("一時ディレクトリの削除に失敗: %v", err)
		}
	}()

	// ロガーを初期化
	err = Init(tempDir)
	if err != nil {
		t.Fatalf("ロガーの初期化に失敗: %v", err)
	}

	// 各ログファイルが存在することを確認
	generalLogFile := filepath.Join(tempDir, "guidara.log")
	apiLogFile := filepath.Join(tempDir, "guidara-api.log")
	claudeLogFile := filepath.Join(tempDir, "guidara-claude.log")

	files := []string{generalLogFile, apiLogFile, claudeLogFile}
	for _, file := range files {
		if _, err := os.Stat(file); os.IsNotExist(err) {
			t.Errorf("ログファイルが作成されていません: %s", file)
		}
	}

	// ロガーインスタンスが作成されていることを確認
	if Logger == nil {
		t.Error("Logger が初期化されていません")
	}
	if APILogger == nil {
		t.Error("APILogger が初期化されていません")
	}
	if ClaudeLogger == nil {
		t.Error("ClaudeLogger が初期化されていません")
	}
}

func TestLogSeparation(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "logger_separation_test")
	if err != nil {
		t.Fatalf("一時ディレクトリの作成に失敗: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("一時ディレクトリの削除に失敗: %v", err)
		}
	}()

	// ロガーを初期化
	err = Init(tempDir)
	if err != nil {
		t.Fatalf("ロガーの初期化に失敗: %v", err)
	}

	// 各ログタイプでテストログを出力
	LogAPIRequest("GET", "/api/test", "127.0.0.1", 200, time.Millisecond*100)
	LogJobStart("job123", "session123", "test prompt", "/tmp")
	Logger.Info("一般ログのテスト")

	// 各ログファイルの内容を確認
	apiLogFile := filepath.Join(tempDir, "guidara-api.log")
	claudeLogFile := filepath.Join(tempDir, "guidara-claude.log")
	generalLogFile := filepath.Join(tempDir, "guidara.log")

	// APIログファイルにAPIログが含まれていることを確認
	apiContent, err := os.ReadFile(apiLogFile)
	if err != nil {
		t.Fatalf("APIログファイルの読み取りに失敗: %v", err)
	}
	if !strings.Contains(string(apiContent), "APIリクエスト") {
		t.Error("APIログファイルにAPIログが含まれていません")
	}

	// Claudeログファイルにジョブログが含まれていることを確認
	claudeContent, err := os.ReadFile(claudeLogFile)
	if err != nil {
		t.Fatalf("Claudeログファイルの読み取りに失敗: %v", err)
	}
	if !strings.Contains(string(claudeContent), "ジョブ開始") {
		t.Error("Claudeログファイルにジョブログが含まれていません")
	}

	// 一般ログファイルに一般ログが含まれていることを確認
	generalContent, err := os.ReadFile(generalLogFile)
	if err != nil {
		t.Fatalf("一般ログファイルの読み取りに失敗: %v", err)
	}
	if !strings.Contains(string(generalContent), "一般ログのテスト") {
		t.Error("一般ログファイルに一般ログが含まれていません")
	}
}

func TestLogConversation(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "logger_conversation_test")
	if err != nil {
		t.Fatalf("一時ディレクトリの作成に失敗: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("一時ディレクトリの削除に失敗: %v", err)
		}
	}()

	// ロガーを初期化
	err = Init(tempDir)
	if err != nil {
		t.Fatalf("ロガーの初期化に失敗: %v", err)
	}

	// 会話ログをテスト
	conv := ConversationLog{
		SessionID:    "test_session",
		JobID:        "test_job",
		Prompt:       "テストプロンプト",
		Response:     "テストレスポンス",
		Duration:     1000,
		IsError:      false,
		ErrorMessage: "",
		WorkingDir:   "/tmp",
		Model:        "claude-3-sonnet",
		NumTurns:     1,
		TokenUsage: struct {
			InputTokens  int `json:"input_tokens,omitempty"`
			OutputTokens int `json:"output_tokens,omitempty"`
		}{
			InputTokens:  100,
			OutputTokens: 200,
		},
	}

	LogConversation(conv)

	// Claudeログファイルに会話ログが出力されていることを確認
	claudeLogFile := filepath.Join(tempDir, "guidara-claude.log")
	content, err := os.ReadFile(claudeLogFile)
	if err != nil {
		t.Fatalf("Claudeログファイルの読み取りに失敗: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "会話ログ") {
		t.Error("Claudeログファイルに会話ログが含まれていません")
	}
	if !strings.Contains(contentStr, "test_session") {
		t.Error("Claudeログファイルにセッション情報が含まれていません")
	}
	if !strings.Contains(contentStr, "テストプロンプト") {
		t.Error("Claudeログファイルにプロンプト情報が含まれていません")
	}
}

func TestGetLogFilePaths(t *testing.T) {
	testDir := "/tmp/logs"

	generalPath := GetLogFile(testDir)
	expectedGeneral := "/tmp/logs/guidara.log"
	if generalPath != expectedGeneral {
		t.Errorf("一般ログファイルパスが間違っています。期待値: %s, 実際値: %s", expectedGeneral, generalPath)
	}

	apiPath := GetAPILogFile(testDir)
	expectedAPI := "/tmp/logs/guidara-api.log"
	if apiPath != expectedAPI {
		t.Errorf("APIログファイルパスが間違っています。期待値: %s, 実際値: %s", expectedAPI, apiPath)
	}

	claudePath := GetClaudeLogFile(testDir)
	expectedClaude := "/tmp/logs/guidara-claude.log"
	if claudePath != expectedClaude {
		t.Errorf("Claudeログファイルパスが間違っています。期待値: %s, 実際値: %s", expectedClaude, claudePath)
	}
}

func TestLoggerNilCheck(t *testing.T) {
	// ロガーがnilの場合にパニックしないことを確認
	originalLogger := Logger
	originalAPILogger := APILogger
	originalClaudeLogger := ClaudeLogger

	Logger = nil
	APILogger = nil
	ClaudeLogger = nil

	// これらの呼び出しがパニックしないことを確認
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ロガーがnilの時にパニックが発生: %v", r)
		}
	}()

	LogAPIRequest("GET", "/test", "127.0.0.1", 200, time.Millisecond)
	LogJobStart("job", "session", "prompt", "/tmp")
	LogJobComplete("job", time.Second, true, "")
	LogConversation(ConversationLog{})

	// ロガーを復元
	Logger = originalLogger
	APILogger = originalAPILogger
	ClaudeLogger = originalClaudeLogger
}

func TestCommandExecutionLogging(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "command_log_test")
	if err != nil {
		t.Fatalf("一時ディレクトリの作成に失敗: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("一時ディレクトリの削除に失敗: %v", err)
		}
	}()

	// ロガーを初期化
	err = Init(tempDir)
	if err != nil {
		t.Fatalf("ロガーの初期化に失敗: %v", err)
	}

	startTime := time.Now()

	// コマンド実行開始のテスト
	cmdLogStart := CommandExecutionLog{
		Command:    "/usr/bin/claude-code",
		Args:       []string{"--print", "--output-format", "json", "test prompt"},
		WorkingDir: "/tmp",
		SessionID:  "test-session-123",
		JobID:      "job-456",
		StartTime:  startTime,
		Environment: map[string]string{
			"TERM":        "xterm-256color",
			"FORCE_COLOR": "1",
		},
	}

	LogCommandStart(cmdLogStart)

	// コマンド実行完了のテスト
	endTime := startTime.Add(2 * time.Second)
	cmdLogComplete := cmdLogStart
	cmdLogComplete.EndTime = endTime
	cmdLogComplete.Duration = endTime.Sub(startTime)
	cmdLogComplete.ExitCode = 0
	cmdLogComplete.OutputSize = 1024
	cmdLogComplete.Success = true

	LogCommandComplete(cmdLogComplete)

	// Claudeログファイルにログが出力されていることを確認
	claudeLogFile := filepath.Join(tempDir, "guidara-claude.log")
	content, err := os.ReadFile(claudeLogFile)
	if err != nil {
		t.Fatalf("Claudeログファイルの読み取りに失敗: %v", err)
	}

	contentStr := string(content)

	// コマンド実行開始ログの確認
	if !strings.Contains(contentStr, "Claude Codeコマンド実行開始") {
		t.Error("Claudeログファイルにコマンド実行開始ログが含まれていません")
	}
	if !strings.Contains(contentStr, "claude-code") {
		t.Error("Claudeログファイルにコマンド名が含まれていません")
	}
	if !strings.Contains(contentStr, "test-session-123") {
		t.Error("Claudeログファイルにセッション情報が含まれていません")
	}

	// コマンド実行完了ログの確認
	if !strings.Contains(contentStr, "Claude Codeコマンド実行完了") {
		t.Error("Claudeログファイルにコマンド実行完了ログが含まれていません")
	}
	if !strings.Contains(contentStr, "\"success\":true") {
		t.Error("Claudeログファイルに成功ステータスが含まれていません")
	}
}

func TestCommandExecutionLoggingWithError(t *testing.T) {
	// テスト用の一時ディレクトリを作成
	tempDir, err := os.MkdirTemp("", "command_error_log_test")
	if err != nil {
		t.Fatalf("一時ディレクトリの作成に失敗: %v", err)
	}
	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			t.Logf("一時ディレクトリの削除に失敗: %v", err)
		}
	}()

	// ロガーを初期化
	err = Init(tempDir)
	if err != nil {
		t.Fatalf("ロガーの初期化に失敗: %v", err)
	}

	startTime := time.Now()

	// エラーありのコマンド実行完了のテスト
	cmdLogError := CommandExecutionLog{
		Command:    "/usr/bin/claude-code",
		Args:       []string{"--invalid-flag"},
		WorkingDir: "/tmp",
		SessionID:  "error-session-789",
		JobID:      "error-job-123",
		StartTime:  startTime,
		EndTime:    startTime.Add(500 * time.Millisecond),
		Duration:   500 * time.Millisecond,
		ExitCode:   1,
		OutputSize: 256,
		Success:    false,
		Error:      "exit status 1",
		Environment: map[string]string{
			"TERM": "xterm-256color",
		},
	}

	LogCommandComplete(cmdLogError)

	// Claudeログファイルにエラーログが出力されていることを確認
	claudeLogFile := filepath.Join(tempDir, "guidara-claude.log")
	content, err := os.ReadFile(claudeLogFile)
	if err != nil {
		t.Fatalf("Claudeログファイルの読み取りに失敗: %v", err)
	}

	contentStr := string(content)

	if !strings.Contains(contentStr, "Claude Codeコマンド実行完了") {
		t.Error("Claudeログファイルにコマンド実行完了ログが含まれていません")
	}
	if !strings.Contains(contentStr, "\"success\":false") {
		t.Error("Claudeログファイルに失敗ステータスが含まれていません")
	}
	if !strings.Contains(contentStr, "exit status 1") {
		t.Error("Claudeログファイルにエラーメッセージが含まれていません")
	}
	if !strings.Contains(contentStr, "error-session-789") {
		t.Error("Claudeログファイルにエラーセッション情報が含まれていません")
	}
}
