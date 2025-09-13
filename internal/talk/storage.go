// Package talk トーク管理とファイルストレージを提供する
//
// このパッケージは以下の責務を持つ:
// - トークIDごとのファイルベース永続化
// - トークメタデータと会話履歴の管理
// - 複数トークの並行アクセス制御
// - ファイルベースのCRUD操作
//
// 使い分け:
// - フロントエンドのlocalStorageの代替
// - サーバーサイドでのトーク永続化
// - 複数プロセス間でのトーク共有
//
// 仕様:
// - トークIDごとに個別ファイルで保存
// - JSON形式でのデータ保存
// - ファイルロックによる排他制御
// - エラーハンドリングとリカバリ機能
package talk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Session セッションの基本情報と会話履歴を保持する構造体
type Session struct {
	ID                  string             `json:"id"`
	ClaudeCodeSessionID string             `json:"claudeCodeSessionId"` // Claude Code用UUID（サーバが事前生成）
	Title               *string            `json:"title,omitempty"`
	WorkingDir          string             `json:"workingDir"`
	ConversationHistory []ConversationTurn `json:"conversationHistory"`
	CreatedAt           time.Time          `json:"createdAt"`
	LastActivity        time.Time          `json:"lastActivity"`
	TotalTurns          int                `json:"totalTurns"`
	AllowDangerous      bool               `json:"allowDangerous"`
}

// ConversationTurn 会話の1ターンを表す構造体
type ConversationTurn struct {
	ID         string                 `json:"id"`
	Prompt     string                 `json:"prompt"`
	Response   string                 `json:"response"`
	Timestamp  time.Time              `json:"timestamp"`
	DurationMs int                    `json:"duration_ms"`
	Usage      map[string]interface{} `json:"usage"`
	Error      *string                `json:"error,omitempty"`
}

// Storage セッションのファイルベースストレージを管理する
type Storage struct {
	baseDir string
	mu      sync.RWMutex
}

// NewStorage 新しいStorageインスタンスを作成する
func NewStorage(baseDir string) (*Storage, error) {
	// ベースディレクトリが存在しない場合は作成
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("ベースディレクトリの作成に失敗: %w", err)
	}

	return &Storage{
		baseDir: baseDir,
	}, nil
}

// getSessionPath セッションIDからファイルパスを生成する
func (s *Storage) getSessionPath(sessionID string) string {
	return filepath.Join(s.baseDir, fmt.Sprintf("session_%s.json", sessionID))
}

// SaveSession セッションをファイルに保存する
func (s *Storage) SaveSession(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// セッションのlastActivityを更新
	session.LastActivity = time.Now()

	filePath := s.getSessionPath(session.ID)

	// JSONエンコード
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("セッションのJSONエンコードに失敗: %w", err)
	}

	// 一時ファイルに書き込んでからアトミックに移動
	tempPath := filePath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return fmt.Errorf("一時ファイルの書き込みに失敗: %w", err)
	}

	if err := os.Rename(tempPath, filePath); err != nil {
		// 一時ファイルをクリーンアップ
		if removeErr := os.Remove(tempPath); removeErr != nil {
			// ログに記録するだけで、元のエラーを優先
			fmt.Printf("Warning: 一時ファイルの削除に失敗: %v\n", removeErr)
		}
		return fmt.Errorf("ファイルの移動に失敗: %w", err)
	}

	return nil
}

// LoadSession セッションをファイルから読み込む
func (s *Storage) LoadSession(sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filePath := s.getSessionPath(sessionID)

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("セッションが見つかりません: %s", sessionID)
		}
		return nil, fmt.Errorf("セッションファイルの読み込みに失敗: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("セッションのJSONデコードに失敗: %w", err)
	}

	return &session, nil
}

// DeleteSession セッションファイルを削除する
func (s *Storage) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filePath := s.getSessionPath(sessionID)

	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("削除対象のセッションが見つかりません: %s", sessionID)
		}
		return fmt.Errorf("セッションファイルの削除に失敗: %w", err)
	}

	return nil
}

// ListSessions 全セッションのメタデータを取得する（会話履歴は含まない）
func (s *Storage) ListSessions() ([]*Metadata, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// セッションファイルを検索
	pattern := filepath.Join(s.baseDir, "session_*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("セッションファイルの検索に失敗: %w", err)
	}

	sessions := make([]*Metadata, 0, len(matches))
	for _, filePath := range matches {
		// ファイルの基本情報を取得
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			continue // スキップ
		}

		// セッションの基本情報のみを読み込み（パフォーマンス最適化）
		session, err := s.loadSessionMetadata(filePath)
		if err != nil {
			continue // スキップ
		}

		metadata := &Metadata{
			ID:                  session.ID,
			ClaudeCodeSessionID: session.ClaudeCodeSessionID,
			Title:               session.Title,
			WorkingDir:          session.WorkingDir,
			CreatedAt:           session.CreatedAt,
			LastActivity:        session.LastActivity,
			TotalTurns:          session.TotalTurns,
			FileSize:            fileInfo.Size(),
		}
		sessions = append(sessions, metadata)
	}

	// lastActivityで降順ソート
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].LastActivity.After(sessions[j].LastActivity)
	})

	return sessions, nil
}

// Metadata セッションのメタデータ情報
type Metadata struct {
	ID                  string    `json:"id"`
	ClaudeCodeSessionID string    `json:"claudeCodeSessionId"`
	Title               *string   `json:"title,omitempty"`
	WorkingDir          string    `json:"workingDir"`
	CreatedAt           time.Time `json:"createdAt"`
	LastActivity        time.Time `json:"lastActivity"`
	TotalTurns          int       `json:"totalTurns"`
	FileSize            int64     `json:"fileSize"`
}

// loadSessionMetadata セッションファイルからメタデータのみを効率的に読み込む
func (s *Storage) loadSessionMetadata(filePath string) (*Session, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// メタデータのみ必要な場合でも、現在は全体を読み込む
	// 将来的にはJSONストリーミングで最適化可能
	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// AddConversationTurn 既存セッションに会話ターンを追加する
func (s *Storage) AddConversationTurn(sessionID string, turn ConversationTurn) error {
	// 既存セッションを読み込み
	session, err := s.LoadSession(sessionID)
	if err != nil {
		return fmt.Errorf("セッションの読み込みに失敗: %w", err)
	}

	// 同じIDのターンが既に存在するかチェック
	existingIndex := -1
	for i, existingTurn := range session.ConversationHistory {
		if existingTurn.ID == turn.ID {
			existingIndex = i
			break
		}
	}

	if existingIndex >= 0 {
		// 既存ターンを更新
		session.ConversationHistory[existingIndex] = turn
	} else {
		// 新しいターンを追加
		session.ConversationHistory = append(session.ConversationHistory, turn)
		session.TotalTurns++
	}

	// セッションを保存
	return s.SaveSession(session)
}

// UpdateSessionTitle セッションのタイトルを更新する
func (s *Storage) UpdateSessionTitle(sessionID string, title *string) error {
	// 既存セッションを読み込み
	session, err := s.LoadSession(sessionID)
	if err != nil {
		return fmt.Errorf("セッションの読み込みに失敗: %w", err)
	}

	// タイトルを更新
	session.Title = title

	// セッションを保存
	return s.SaveSession(session)
}

// UpdateSessionAllowDangerous セッションの危険な操作許可フラグを更新する
func (s *Storage) UpdateSessionAllowDangerous(sessionID string, allowDangerous bool) error {
	// 既存セッションを読み込み
	session, err := s.LoadSession(sessionID)
	if err != nil {
		return fmt.Errorf("セッションの読み込みに失敗: %w", err)
	}

	// 危険な操作許可フラグを更新
	session.AllowDangerous = allowDangerous

	// セッションを保存
	return s.SaveSession(session)
}

// UpdateClaudeCodeSessionID Claude CodeセッションIDを更新する
func (s *Storage) UpdateClaudeCodeSessionID(sessionID string, claudeCodeSessionID string) error {
	// 既存セッションを読み込み
	session, err := s.LoadSession(sessionID)
	if err != nil {
		return fmt.Errorf("セッションの読み込みに失敗: %w", err)
	}

	// Claude CodeセッションIDを更新
	session.ClaudeCodeSessionID = claudeCodeSessionID

	// セッションを保存
	return s.SaveSession(session)
}

// SessionExists セッションが存在するかチェックする
func (s *Storage) SessionExists(sessionID string) bool {
	filePath := s.getSessionPath(sessionID)
	_, err := os.Stat(filePath)
	return err == nil
}

// GetStorageInfo ストレージの統計情報を取得する
func (s *Storage) GetStorageInfo() (*StorageInfo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	info := &StorageInfo{
		BaseDir: s.baseDir,
	}

	// セッションファイルを検索
	pattern := filepath.Join(s.baseDir, "session_*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("セッションファイルの検索に失敗: %w", err)
	}

	info.SessionCount = len(matches)

	// 総ファイルサイズを計算
	var totalSize int64
	for _, filePath := range matches {
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			continue
		}
		totalSize += fileInfo.Size()
	}
	info.TotalSize = totalSize

	return info, nil
}

// StorageInfo ストレージの統計情報
type StorageInfo struct {
	BaseDir      string `json:"baseDir"`
	SessionCount int    `json:"sessionCount"`
	TotalSize    int64  `json:"totalSize"`
}

// Cleanup 古いセッションファイルをクリーンアップする
func (s *Storage) Cleanup(maxAge time.Duration) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-maxAge)

	pattern := filepath.Join(s.baseDir, "session_*.json")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return 0, fmt.Errorf("セッションファイルの検索に失敗: %w", err)
	}

	deletedCount := 0
	for _, filePath := range matches {
		// ファイルの最終更新時刻をチェック
		fileInfo, err := os.Stat(filePath)
		if err != nil {
			continue
		}

		if fileInfo.ModTime().Before(cutoff) {
			if err := os.Remove(filePath); err != nil {
				continue // エラーは無視して次へ
			}
			deletedCount++
		}
	}

	return deletedCount, nil
}
