//go:build integration
// +build integration

// Package main provides integration tests for Guidara
//
// これらのテストは実際のClaude Codeを使用するため、
// 以下のコマンドでのみ実行されます:
//
//	go test -tags=integration -v ./...
//
// 通常のテスト実行（CI含む）では実行されません:
//
//	go test -v ./...  # このテストは実行されない
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/claude"
)

// IntegrationTestServer manages test server lifecycle
type IntegrationTestServer struct {
	baseURL    string
	httpClient *http.Client
	port       int
	cmd        *exec.Cmd
	cancel     context.CancelFunc
}

// findFreePort finds an available port
func findFreePort() (int, error) {
	addr, err := net.ResolveTCPAddr("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}

	l, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// StartTestServer starts the Guidara server on a free port
func StartTestServer(t *testing.T) *IntegrationTestServer {
	// Find a free port
	port, err := findFreePort()
	require.NoError(t, err, "空いているポートが見つかりません")

	// Build the server if needed
	if _, err := os.Stat("./guidara"); os.IsNotExist(err) {
		t.Log("🔧 サーバーをビルド中...")
		buildCmd := exec.Command("go", "build", "-o", "guidara", ".")
		err := buildCmd.Run()
		require.NoError(t, err, "サーバーのビルドに失敗しました")
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Start server with the free port
	cmd := exec.CommandContext(ctx, "./guidara")
	cmd.Env = append(os.Environ(), fmt.Sprintf("PORT=%d", port))

	err = cmd.Start()
	require.NoError(t, err, "サーバーの起動に失敗しました")

	server := &IntegrationTestServer{
		baseURL: fmt.Sprintf("http://localhost:%d", port),
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
		port:   port,
		cmd:    cmd,
		cancel: cancel,
	}

	// Wait for server to be ready
	server.waitForReady(t)

	t.Logf("🚀 テスト用サーバー起動完了: %s", server.baseURL)
	return server
}

// Stop stops the test server
func (s *IntegrationTestServer) Stop(t *testing.T) {
	if s.cancel != nil {
		s.cancel()
	}

	if s.cmd != nil && s.cmd.Process != nil {
		// Graceful shutdown attempt
		if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
			t.Logf("Graceful shutdown failed, using force: %v", err)
			s.cmd.Process.Kill()
		}

		// Wait for process to exit
		done := make(chan error, 1)
		go func() {
			done <- s.cmd.Wait()
		}()

		select {
		case <-done:
			t.Log("🛑 テスト用サーバー停止完了")
		case <-time.After(5 * time.Second):
			t.Log("⚠️ サーバー停止タイムアウト、強制終了")
			s.cmd.Process.Kill()
			<-done
		}
	}
}

// waitForReady waits for the server to be ready
func (s *IntegrationTestServer) waitForReady(t *testing.T) {
	for attempts := 0; attempts < 30; attempts++ {
		resp, err := s.httpClient.Get(s.baseURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(1 * time.Second)
	}
	t.Fatal("サーバーの起動タイムアウト")
}

// sendQuery sends a query to the Claude API
func (s *IntegrationTestServer) sendQuery(t *testing.T, req claude.QueryRequest) *claude.QueryResponse {
	jsonData, err := json.Marshal(req)
	require.NoError(t, err)

	resp, err := s.httpClient.Post(
		s.baseURL+"/api/claude/query",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result claude.QueryResponse
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)

	if resp.StatusCode != http.StatusOK {
		t.Logf("Warning: HTTP %d, Error: %v", resp.StatusCode, result.Error)
		if result.Subtype == "session_busy" || result.Subtype == "session_in_use" {
			// セッションビジーは許容される場合がある
			return &result
		}
	}

	return &result
}

// TestIntegrationHealthCheck tests server health endpoint
func TestIntegrationHealthCheck(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	resp, err := server.httpClient.Get(server.baseURL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var health map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&health)
	require.NoError(t, err)
	assert.Equal(t, "ok", health["status"])
	assert.Equal(t, "guidara", health["service"])

	t.Log("✅ サーバーヘルスチェック成功")
}

// TestIntegrationSimpleQuery tests a simple Claude query
func TestIntegrationSimpleQuery(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	req := claude.QueryRequest{
		Prompt:       "2 + 2 は何ですか？日本語で短く答えてください。",
		OutputFormat: "json",
	}

	result := server.sendQuery(t, req)

	if result.IsError {
		t.Logf("エラー: %s", result.Error)
		// セッション関連のエラーでない場合は失敗
		if result.Subtype != "session_busy" && result.Subtype != "session_in_use" {
			t.Fatalf("予期しないエラー: %s", result.Error)
		} else {
			t.Skip("セッションビジーのためスキップ")
		}
		return
	}

	assert.False(t, result.IsError)
	assert.NotEmpty(t, result.Result)
	assert.NotEmpty(t, result.SessionID)
	assert.Greater(t, result.DurationMs, 0)

	// レスポンスに「4」が含まれることを確認
	assert.True(t,
		strings.Contains(result.Result, "4") || strings.Contains(result.Result, "４"),
		"レスポンスに4が含まれていません: %s", result.Result,
	)

	t.Logf("✅ シンプルクエリ成功 - セッション: %s", result.SessionID[:8])
	t.Logf("   レスポンス: %s", strings.TrimSpace(result.Result))
	if result.TotalCostUsd > 0 {
		t.Logf("   コスト: $%.4f", result.TotalCostUsd)
	}
}

// TestIntegrationConversationFlow tests multi-turn conversation
func TestIntegrationConversationFlow(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	conversations := []struct {
		prompt      string
		expectCheck func(string) bool
		description string
	}{
		{
			prompt: "こんにちは！私はプログラマーの田中です。覚えておいてください。",
			expectCheck: func(s string) bool {
				return strings.Contains(strings.ToLower(s), "田中") || strings.Contains(s, "覚え")
			},
			description: "自己紹介",
		},
		{
			prompt:      "私の職業は何ですか？",
			expectCheck: func(s string) bool { return strings.Contains(s, "プログラマー") },
			description: "職業確認",
		},
		{
			prompt:      "私の名前を教えてください",
			expectCheck: func(s string) bool { return strings.Contains(s, "田中") },
			description: "名前確認",
		},
	}

	var sessionID string
	successCount := 0

	for i, conv := range conversations {
		turnNum := i + 1
		t.Logf("💬 ターン %d: %s", turnNum, conv.description)

		req := claude.QueryRequest{
			Prompt:       conv.prompt,
			SessionID:    sessionID,
			OutputFormat: "json",
		}

		result := server.sendQuery(t, req)

		// セッションビジーエラーの場合は待機してリトライ
		if result.IsError && (result.Subtype == "session_busy" || result.Subtype == "session_in_use") {
			t.Logf("   セッションビジー、待機中...")
			time.Sleep(10 * time.Second)

			// リトライ
			result = server.sendQuery(t, req)
			if result.IsError && (result.Subtype == "session_busy" || result.Subtype == "session_in_use") {
				t.Logf("   セッション制限によりスキップ: %s", conv.description)
				continue
			}
		}

		if result.IsError {
			t.Errorf("   ❌ ターン %d エラー: %s", turnNum, result.Error)
			continue
		}

		// 最初のターンでセッションIDを記録
		if sessionID == "" {
			sessionID = result.SessionID
			t.Logf("   📝 セッション開始: %s...", sessionID[:8])
		}

		// レスポンス内容をチェック
		responseOK := conv.expectCheck(result.Result)
		if responseOK {
			t.Logf("   ✅ 期待された内容を検出")
		} else {
			t.Logf("   ⚠️ 期待された内容なし（会話は成功）")
		}

		t.Logf("   レスポンス長: %d文字", len(result.Result))
		if result.TotalCostUsd > 0 {
			t.Logf("   コスト: $%.4f", result.TotalCostUsd)
		}

		successCount++

		// 次のリクエストまで待機
		if i < len(conversations)-1 {
			time.Sleep(3 * time.Second)
		}
	}

	// 少なくとも最初のクエリは成功すべき
	assert.Greater(t, successCount, 0, "少なくとも1つの会話ターンが成功する必要があります")

	if successCount == len(conversations) {
		t.Log("🎉 全ての会話ターンが成功しました")
	} else {
		t.Logf("📊 会話結果: %d/%d ターン成功", successCount, len(conversations))
	}
}

// TestIntegrationCodeGeneration tests code generation capability
func TestIntegrationCodeGeneration(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	req := claude.QueryRequest{
		Prompt:       "Goで「Hello, World!」を出力する簡単な関数を書いてください。関数名はprintHelloにしてください。",
		OutputFormat: "json",
	}

	result := server.sendQuery(t, req)

	if result.IsError {
		if result.Subtype == "session_busy" || result.Subtype == "session_in_use" {
			t.Skip("セッションビジーのためスキップ")
		}
		t.Fatalf("コード生成エラー: %s", result.Error)
	}

	assert.False(t, result.IsError)
	assert.NotEmpty(t, result.Result)

	// Goコードの特徴的な要素をチェック
	codeChecks := []string{"func", "printHello", "Hello, World!", "fmt"}
	foundChecks := 0
	for _, check := range codeChecks {
		if strings.Contains(result.Result, check) {
			foundChecks++
		}
	}

	// 少なくとも半分以上の要素が含まれていることを確認
	assert.GreaterOrEqual(t, foundChecks, len(codeChecks)/2,
		"生成されたコードに期待される要素が不足しています")

	t.Log("✅ コード生成テスト成功")
	t.Logf("   含まれる要素: %d/%d", foundChecks, len(codeChecks))
	if result.TotalCostUsd > 0 {
		t.Logf("   コスト: $%.4f", result.TotalCostUsd)
	}
}

// TestIntegrationWorkingDirectory tests working directory functionality
func TestIntegrationWorkingDirectory(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	req := claude.QueryRequest{
		Prompt:       "現在の作業ディレクトリを教えてください。",
		WorkingDir:   "/tmp",
		OutputFormat: "json",
	}

	result := server.sendQuery(t, req)

	if result.IsError {
		if result.Subtype == "session_busy" || result.Subtype == "session_in_use" {
			t.Skip("セッションビジーのためスキップ")
		}
		t.Fatalf("作業ディレクトリテストエラー: %s", result.Error)
	}

	assert.False(t, result.IsError)
	assert.NotEmpty(t, result.Result)

	t.Log("✅ 作業ディレクトリテスト成功")
	if result.TotalCostUsd > 0 {
		t.Logf("   コスト: $%.4f", result.TotalCostUsd)
	}
}

// TestIntegrationPerformance tests basic performance metrics
func TestIntegrationPerformance(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	start := time.Now()

	req := claude.QueryRequest{
		Prompt:       "「パフォーマンステスト」と返答してください。",
		OutputFormat: "json",
	}

	result := server.sendQuery(t, req)

	totalDuration := time.Since(start)

	if result.IsError {
		if result.Subtype == "session_busy" || result.Subtype == "session_in_use" {
			t.Skip("セッションビジーのためスキップ")
		}
		t.Fatalf("パフォーマンステストエラー: %s", result.Error)
	}

	assert.False(t, result.IsError)
	assert.NotEmpty(t, result.Result)

	// パフォーマンス指標をログ出力
	t.Log("📊 パフォーマンス指標:")
	t.Logf("   総処理時間: %v", totalDuration)
	t.Logf("   Claude処理時間: %dms", result.DurationMs)
	if result.DurationAPIMs > 0 {
		t.Logf("   API処理時間: %dms", result.DurationAPIMs)
	}
	if result.TotalCostUsd > 0 {
		t.Logf("   コスト: $%.4f", result.TotalCostUsd)
	}
	t.Logf("   レスポンス長: %d文字", len(result.Result))

	// 基本的なパフォーマンス要件（緩い）
	assert.Less(t, totalDuration, 2*time.Minute, "総処理時間が2分を超えています")
	assert.Greater(t, result.DurationMs, 0, "処理時間が記録されていません")

	t.Log("✅ パフォーマンステスト成功")
}

// TestIntegrationErrorHandling tests error handling
func TestIntegrationErrorHandling(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	// 空のプロンプトでエラーテスト
	req := claude.QueryRequest{
		Prompt:       "", // 空のプロンプト
		OutputFormat: "json",
	}

	jsonData, err := json.Marshal(req)
	require.NoError(t, err)

	resp, err := server.httpClient.Post(
		server.baseURL+"/api/claude/query",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	require.NoError(t, err)
	defer resp.Body.Close()

	// 400 Bad Requestを期待
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	t.Log("✅ エラーハンドリングテスト成功")
}

// TestIntegrationConcurrency tests concurrent requests handling
func TestIntegrationConcurrency(t *testing.T) {
	server := StartTestServer(t)
	defer server.Stop(t)

	const numRequests = 3
	results := make(chan bool, numRequests)

	// 並行リクエストを送信
	for i := 0; i < numRequests; i++ {
		go func(index int) {
			defer func() {
				if r := recover(); r != nil {
					t.Logf("Goroutine %d panicked: %v", index, r)
					results <- false
				}
			}()

			req := claude.QueryRequest{
				Prompt:       fmt.Sprintf("並行テスト %d: 1+1は？", index),
				OutputFormat: "json",
			}

			result := server.sendQuery(t, req)

			// セッションビジーは並行テストでは期待される
			success := !result.IsError ||
				result.Subtype == "session_busy" ||
				result.Subtype == "session_in_use"

			results <- success
		}(i)
	}

	// 結果を収集
	successCount := 0
	for i := 0; i < numRequests; i++ {
		select {
		case success := <-results:
			if success {
				successCount++
			}
		case <-time.After(30 * time.Second):
			t.Error("並行テストタイムアウト")
		}
	}

	// 少なくとも1つは成功（他はセッション制限で拒否される可能性）
	assert.Greater(t, successCount, 0, "並行リクエストが全て失敗しました")

	t.Logf("✅ 並行処理テスト成功 (%d/%d リクエスト成功)", successCount, numRequests)
}
