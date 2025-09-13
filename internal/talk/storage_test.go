package talk

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestNewStorage(t *testing.T) {
	// 一時ディレクトリを作成
	tempDir := t.TempDir()

	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	if storage.baseDir != tempDir {
		t.Errorf("Expected baseDir %s, got %s", tempDir, storage.baseDir)
	}

	// ディレクトリが作成されているかチェック
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Error("Base directory was not created")
	}
}

func TestSaveAndLoadSession(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// テスト用セッションを作成
	now := time.Now()
	session := &Session{
		ID:         "test-session-1",
		Title:      stringPtr("テストセッション"),
		WorkingDir: "/tmp",
		ConversationHistory: []ConversationTurn{
			{
				ID:         "turn-1",
				Prompt:     "こんにちは",
				Response:   "こんにちは！",
				Timestamp:  now,
				DurationMs: 1000,
				Usage:      map[string]interface{}{"input_tokens": 10, "output_tokens": 15},
			},
		},
		CreatedAt:    now,
		LastActivity: now,
		TotalTurns:   1,
	}

	// セッションを保存
	if err := storage.SaveSession(session); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// セッションを読み込み
	loaded, err := storage.LoadSession("test-session-1")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	// データの比較
	if loaded.ID != session.ID {
		t.Errorf("Expected ID %s, got %s", session.ID, loaded.ID)
	}
	if *loaded.Title != *session.Title {
		t.Errorf("Expected Title %s, got %s", *session.Title, *loaded.Title)
	}
	if loaded.WorkingDir != session.WorkingDir {
		t.Errorf("Expected WorkingDir %s, got %s", session.WorkingDir, loaded.WorkingDir)
	}
	if len(loaded.ConversationHistory) != 1 {
		t.Errorf("Expected 1 conversation turn, got %d", len(loaded.ConversationHistory))
	}
	if loaded.TotalTurns != 1 {
		t.Errorf("Expected TotalTurns 1, got %d", loaded.TotalTurns)
	}
}

func TestLoadNonExistentSession(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	_, err = storage.LoadSession("non-existent")
	if err == nil {
		t.Error("Expected error when loading non-existent session")
	}
}

func TestDeleteSession(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// テストセッションを作成・保存
	session := &Session{
		ID:         "test-delete",
		WorkingDir: "/tmp",
		CreatedAt:  time.Now(),
	}

	if err := storage.SaveSession(session); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// ファイルが存在することを確認
	if !storage.SessionExists("test-delete") {
		t.Error("Session should exist before deletion")
	}

	// セッションを削除
	if err := storage.DeleteSession("test-delete"); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	// ファイルが削除されたことを確認
	if storage.SessionExists("test-delete") {
		t.Error("Session should not exist after deletion")
	}
}

func TestListSessions(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// 複数のテストセッションを作成
	sessions := []*Session{
		{
			ID:         "session-1",
			Title:      stringPtr("セッション1"),
			WorkingDir: "/tmp",
			CreatedAt:  time.Now().Add(-2 * time.Hour),
			TotalTurns: 5,
		},
		{
			ID:         "session-2",
			Title:      stringPtr("セッション2"),
			WorkingDir: "/home",
			CreatedAt:  time.Now().Add(-1 * time.Hour),
			TotalTurns: 3,
		},
		{
			ID:         "session-3",
			WorkingDir: "/var",
			CreatedAt:  time.Now(),
			TotalTurns: 1,
		},
	}

	// セッションを保存
	for _, session := range sessions {
		if err := storage.SaveSession(session); err != nil {
			t.Fatalf("SaveSession failed: %v", err)
		}
	}

	// セッション一覧を取得
	metadata, err := storage.ListSessions()
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(metadata) != 3 {
		t.Errorf("Expected 3 sessions, got %d", len(metadata))
	}

	// lastActivityで降順ソートされているかチェック
	// （最新のものが最初に来る）
	if metadata[0].ID != "session-3" {
		t.Errorf("Expected first session to be session-3, got %s", metadata[0].ID)
	}
}

func TestAddConversationTurn(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// 初期セッションを作成
	session := &Session{
		ID:                  "test-turn",
		WorkingDir:          "/tmp",
		ConversationHistory: []ConversationTurn{},
		CreatedAt:           time.Now(),
		TotalTurns:          0,
	}

	if err := storage.SaveSession(session); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// 新しいターンを追加
	turn := ConversationTurn{
		ID:         "turn-1",
		Prompt:     "テストプロンプト",
		Response:   "テストレスポンス",
		Timestamp:  time.Now(),
		DurationMs: 2000,
		Usage:      map[string]interface{}{"input_tokens": 20, "output_tokens": 30},
	}

	if err := storage.AddConversationTurn("test-turn", turn); err != nil {
		t.Fatalf("AddConversationTurn failed: %v", err)
	}

	// セッションを再読み込みして確認
	loaded, err := storage.LoadSession("test-turn")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	if len(loaded.ConversationHistory) != 1 {
		t.Errorf("Expected 1 conversation turn, got %d", len(loaded.ConversationHistory))
	}
	if loaded.TotalTurns != 1 {
		t.Errorf("Expected TotalTurns 1, got %d", loaded.TotalTurns)
	}
	if loaded.ConversationHistory[0].Prompt != "テストプロンプト" {
		t.Errorf("Expected prompt 'テストプロンプト', got '%s'", loaded.ConversationHistory[0].Prompt)
	}
}

func TestUpdateSessionTitle(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// 初期セッションを作成
	session := &Session{
		ID:         "test-title",
		Title:      stringPtr("元のタイトル"),
		WorkingDir: "/tmp",
		CreatedAt:  time.Now(),
	}

	if err := storage.SaveSession(session); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// タイトルを更新
	newTitle := "新しいタイトル"
	if err := storage.UpdateSessionTitle("test-title", &newTitle); err != nil {
		t.Fatalf("UpdateSessionTitle failed: %v", err)
	}

	// セッションを再読み込みして確認
	loaded, err := storage.LoadSession("test-title")
	if err != nil {
		t.Fatalf("LoadSession failed: %v", err)
	}

	if loaded.Title == nil || *loaded.Title != newTitle {
		t.Errorf("Expected title '%s', got '%v'", newTitle, loaded.Title)
	}
}

func TestGetStorageInfo(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// テストセッションを作成
	session := &Session{
		ID:         "info-test",
		WorkingDir: "/tmp",
		CreatedAt:  time.Now(),
	}

	if err := storage.SaveSession(session); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// ストレージ情報を取得
	info, err := storage.GetStorageInfo()
	if err != nil {
		t.Fatalf("GetStorageInfo failed: %v", err)
	}

	if info.BaseDir != tempDir {
		t.Errorf("Expected baseDir %s, got %s", tempDir, info.BaseDir)
	}
	if info.SessionCount != 1 {
		t.Errorf("Expected session count 1, got %d", info.SessionCount)
	}
	if info.TotalSize <= 0 {
		t.Errorf("Expected positive total size, got %d", info.TotalSize)
	}
}

func TestCleanup(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}

	// 古いセッションを作成
	oldSession := &Session{
		ID:         "old-session",
		WorkingDir: "/tmp",
		CreatedAt:  time.Now().Add(-24 * time.Hour),
	}

	// 新しいセッションを作成
	newSession := &Session{
		ID:         "new-session",
		WorkingDir: "/tmp",
		CreatedAt:  time.Now(),
	}

	if err := storage.SaveSession(oldSession); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}
	if err := storage.SaveSession(newSession); err != nil {
		t.Fatalf("SaveSession failed: %v", err)
	}

	// ファイルの最終更新時刻を古く設定（テスト用）
	oldFilePath := storage.getSessionPath("old-session")
	pastTime := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(oldFilePath, pastTime, pastTime); err != nil {
		t.Fatalf("Failed to change file times: %v", err)
	}

	// 24時間より古いファイルをクリーンアップ
	deletedCount, err := storage.Cleanup(24 * time.Hour)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	if deletedCount != 1 {
		t.Errorf("Expected 1 deleted file, got %d", deletedCount)
	}

	// 古いセッションが削除され、新しいセッションは残っているかチェック
	if storage.SessionExists("old-session") {
		t.Error("Old session should have been deleted")
	}
	if !storage.SessionExists("new-session") {
		t.Error("New session should still exist")
	}
}

// TestUpdateClaudeCodeSessionID Claude CodeセッションIDの更新をテストする
func TestUpdateClaudeCodeSessionID(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := NewStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	// テスト用セッションを作成
	session := &Session{
		ID:                  "test-session",
		WorkingDir:          "/tmp/test",
		ClaudeCodeSessionID: "old-session-id",
		ConversationHistory: []ConversationTurn{},
		CreatedAt:           time.Now(),
		LastActivity:        time.Now(),
	}

	// セッションを保存
	err = storage.SaveSession(session)
	if err != nil {
		t.Fatalf("Failed to save session: %v", err)
	}

	// Claude CodeセッションIDを更新
	newClaudeSessionID := "new-session-id"
	err = storage.UpdateClaudeCodeSessionID("test-session", newClaudeSessionID)
	if err != nil {
		t.Fatalf("Failed to update Claude Code session ID: %v", err)
	}

	// セッションを再読み込みして確認
	loaded, err := storage.LoadSession("test-session")
	if err != nil {
		t.Fatalf("Failed to load session: %v", err)
	}
	if loaded.ClaudeCodeSessionID != newClaudeSessionID {
		t.Errorf("Expected Claude Code session ID %s, got %s", newClaudeSessionID, loaded.ClaudeCodeSessionID)
	}

	// 存在しないセッションを更新しようとした場合はエラー
	err = storage.UpdateClaudeCodeSessionID("non-existent", "some-id")
	if err == nil {
		t.Error("Expected error for non-existent session")
	}
	if !strings.Contains(err.Error(), "セッションの読み込みに失敗") {
		t.Errorf("Expected error message to contain 'セッションの読み込みに失敗', got: %v", err)
	}
}

// ヘルパー関数
func stringPtr(s string) *string {
	return &s
}
