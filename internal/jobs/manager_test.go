// Package jobs provides async job management for Claude Code queries
package jobs

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/claude"
	"guidara/internal/talk"
)

// モックAPIエグゼキューター
type mockAPIExecutor struct {
	mockResponse   *claude.QueryResponse
	mockError      error
	executionDelay time.Duration
	responses      map[string]*claude.QueryResponse // プロンプト別のレスポンスマップ
}

func (m *mockAPIExecutor) ExecuteWithTimeout(req claude.QueryRequest, _ time.Duration) (*claude.QueryResponse, error) {
	if m.executionDelay > 0 {
		time.Sleep(m.executionDelay)
	}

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
		SessionID:  req.SessionID,
		DurationMs: 1000,
		NumTurns:   1,
	}, nil
}

func (m *mockAPIExecutor) ValidateSessionID(_ string) bool {
	return true
}

func (m *mockAPIExecutor) Execute(ctx context.Context, req claude.QueryRequest) (*claude.QueryResponse, error) {
	if m.executionDelay > 0 {
		select {
		case <-time.After(m.executionDelay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	// プロンプト別のレスポンスをチェック
	if m.responses != nil {
		if response, exists := m.responses[req.Prompt]; exists {
			return response, nil
		}
	}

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
		SessionID:  req.SessionID,
		DurationMs: 1000,
		NumTurns:   1,
	}, nil
}

func TestNewManager(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil) // sessionStorage can be nil for tests

	assert.NotNil(t, manager)
	assert.NotNil(t, manager.claudeAPI)
	assert.NotNil(t, manager.jobs)
}

func TestStartJob(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{
		Prompt:       "テストプロンプト",
		SessionID:    "test-session-123",
		WorkingDir:   "/tmp",
		OutputFormat: "json",
	}

	jobID, err := manager.StartJob(req)
	require.NoError(t, err)
	assert.NotEmpty(t, jobID)

	// マネージャーにジョブが追加されていることを確認
	retrievedJob, err := manager.GetJobStatus(jobID)
	require.NoError(t, err)
	assert.NotNil(t, retrievedJob)
	assert.Equal(t, jobID, retrievedJob.ID)
	assert.Equal(t, req, retrievedJob.Request)
	assert.False(t, retrievedJob.CreatedAt.IsZero())
}

func TestGetJobStatus(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	// 存在しないジョブ
	_, err := manager.GetJobStatus("nonexistent")
	assert.Error(t, err)

	// 実際のジョブを作成して取得
	req := claude.QueryRequest{Prompt: "テスト"}
	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	retrievedJob, err := manager.GetJobStatus(jobID)
	require.NoError(t, err)
	assert.NotNil(t, retrievedJob)
	assert.Equal(t, jobID, retrievedJob.ID)
}

func TestGetJobResult(t *testing.T) {
	mockResponse := &claude.QueryResponse{
		Type:       "result",
		Subtype:    "text_response",
		IsError:    false,
		Result:     "成功レスポンス",
		SessionID:  "test-session-456",
		DurationMs: 1500,
		NumTurns:   1,
	}

	mockAPI := &mockAPIExecutor{mockResponse: mockResponse}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{
		Prompt:    "テストプロンプト",
		SessionID: "test-session-456",
	}

	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブの実行を待つ
	time.Sleep(100 * time.Millisecond)

	result, err := manager.GetJobResult(jobID)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, mockResponse.Result, result.Result)
	assert.Equal(t, mockResponse.SessionID, result.SessionID)
}

func TestGetJobResultNotFound(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	_, err := manager.GetJobResult("nonexistent")
	assert.Error(t, err)
}

func TestJobExecution(t *testing.T) {
	mockResponse := &claude.QueryResponse{
		Type:       "result",
		Subtype:    "text_response",
		IsError:    false,
		Result:     "実行成功",
		SessionID:  "test-session-789",
		DurationMs: 2000,
		NumTurns:   1,
	}

	mockAPI := &mockAPIExecutor{mockResponse: mockResponse}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{
		Prompt:    "実行テスト",
		SessionID: "test-session-789",
	}

	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブが実行完了するまで待つ
	for i := 0; i < 50; i++ { // 最大5秒待つ
		time.Sleep(100 * time.Millisecond)
		currentJob, err := manager.GetJobStatus(jobID)
		if err == nil && currentJob != nil && currentJob.Status == StatusCompleted {
			break
		}
	}

	completedJob, err := manager.GetJobStatus(jobID)
	require.NoError(t, err)
	require.NotNil(t, completedJob)
	assert.Equal(t, StatusCompleted, completedJob.Status)
	assert.NotNil(t, completedJob.StartedAt)
	assert.NotNil(t, completedJob.CompletedAt)
	assert.Empty(t, completedJob.Error)

	// 結果を確認
	result, err := manager.GetJobResult(jobID)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, mockResponse.Result, result.Result)
}

func TestJobExecutionError(t *testing.T) {
	mockError := errors.New("実行エラー")
	mockAPI := &mockAPIExecutor{mockError: mockError}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{Prompt: "エラーテスト"}
	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブが失敗するまで待つ
	for i := 0; i < 50; i++ { // 最大5秒待つ
		time.Sleep(100 * time.Millisecond)
		currentJob, err := manager.GetJobStatus(jobID)
		if err == nil && currentJob != nil && currentJob.Status == StatusFailed {
			break
		}
	}

	failedJob, err := manager.GetJobStatus(jobID)
	require.NoError(t, err)
	require.NotNil(t, failedJob)
	assert.Equal(t, StatusFailed, failedJob.Status)
	assert.NotNil(t, failedJob.StartedAt)
	assert.NotNil(t, failedJob.CompletedAt)
	assert.Contains(t, failedJob.Error, "実行エラー")

	// 結果がエラーであることを確認
	_, err = manager.GetJobResult(jobID)
	assert.Error(t, err)
}

func TestJobCancellation(t *testing.T) {
	// 長時間実行されるモックを作成
	mockAPI := &mockAPIExecutor{
		executionDelay: 2 * time.Second,
		mockResponse: &claude.QueryResponse{
			Type:   "result",
			Result: "遅延レスポンス",
		},
	}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{Prompt: "長時間実行テスト"}
	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブが開始されるまで少し待つ
	time.Sleep(100 * time.Millisecond)

	// ジョブをキャンセル
	err = manager.CancelJob(jobID)
	assert.NoError(t, err)

	// キャンセルが反映されるまで待つ
	time.Sleep(100 * time.Millisecond)

	canceledJob, err := manager.GetJobStatus(jobID)
	require.NoError(t, err)
	require.NotNil(t, canceledJob)
	assert.Equal(t, StatusFailed, canceledJob.Status)
	assert.Contains(t, canceledJob.Error, "cancelled")
}

func TestJobCancellationNotFound(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	err := manager.CancelJob("nonexistent")
	assert.Error(t, err)
}

func TestJobCleanup(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	req := claude.QueryRequest{Prompt: "クリーンアップテスト"}
	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブが完了するまで待つ
	time.Sleep(200 * time.Millisecond)

	// ジョブが存在することを確認
	_, err = manager.GetJobStatus(jobID)
	assert.NoError(t, err)

	// 手動でクリーンアップを実行（通常は自動的に実行される）
	manager.cleanup()

	// 完了から1時間経過していないので、まだ存在するはず
	_, err = manager.GetJobStatus(jobID)
	assert.NoError(t, err)
}

func TestConcurrentJobExecution(t *testing.T) {
	mockAPI := &mockAPIExecutor{
		executionDelay: 100 * time.Millisecond,
	}
	manager := NewManager(mockAPI, nil)

	// 複数のジョブを並行実行
	numJobs := 5
	jobIDs := make([]string, numJobs)

	for i := 0; i < numJobs; i++ {
		req := claude.QueryRequest{
			Prompt: fmt.Sprintf("並行実行テスト %d", i),
		}
		jobID, err := manager.StartJob(req)
		require.NoError(t, err)
		jobIDs[i] = jobID
	}

	// すべてのジョブが完了するまで待つ
	completed := 0
	for attempt := 0; attempt < 100 && completed < numJobs; attempt++ {
		time.Sleep(50 * time.Millisecond)
		completed = 0
		for i := 0; i < numJobs; i++ {
			job, err := manager.GetJobStatus(jobIDs[i])
			if err == nil && job != nil && job.Status == StatusCompleted {
				completed++
			}
		}
	}

	assert.Equal(t, numJobs, completed, "すべてのジョブが完了すべき")

	// すべてのジョブの結果を確認
	for i := 0; i < numJobs; i++ {
		result, err := manager.GetJobResult(jobIDs[i])
		assert.NoError(t, err, "ジョブ %d の結果取得にエラーが発生", i)
		assert.NotNil(t, result, "ジョブ %d の結果が存在すべき", i)
	}
}

func TestSessionConflictPrevention(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	claudeSessionID := "test-claude-session-123"

	// 最初のジョブを開始 - Claude Codeセッションを使用
	req1 := claude.QueryRequest{
		Prompt:    "First job",
		SessionID: claudeSessionID,
	}

	jobID1, err := manager.StartJob(req1)
	require.NoError(t, err)
	assert.NotEmpty(t, jobID1)

	// 同じClaude Codeセッションで2番目のジョブを開始しようとする
	req2 := claude.QueryRequest{
		Prompt:    "Second job",
		SessionID: claudeSessionID,
	}

	jobID2, err := manager.StartJob(req2)
	assert.Error(t, err, "同じClaude Codeセッションでの並行実行はエラーになるべき")
	assert.Empty(t, jobID2)
	assert.Contains(t, err.Error(), "already in use", "エラーメッセージにセッション使用中が含まれるべき")

	// 最初のジョブが完了するまで待つ
	for attempt := 0; attempt < 50; attempt++ {
		job, err := manager.GetJobStatus(jobID1)
		if err == nil && job != nil && (job.Status == StatusCompleted || job.Status == StatusFailed) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// 最初のジョブが完了した後は、同じセッションで新しいジョブを開始できる
	req3 := claude.QueryRequest{
		Prompt:    "Third job",
		SessionID: claudeSessionID,
	}

	jobID3, err := manager.StartJob(req3)
	assert.NoError(t, err, "最初のジョブ完了後は同じセッションで新しいジョブを開始できるべき")
	assert.NotEmpty(t, jobID3)
}

func TestDifferentSessionsConcurrency(t *testing.T) {
	mockAPI := &mockAPIExecutor{}
	manager := NewManager(mockAPI, nil)

	// 異なるClaude Codeセッションでは並行実行可能
	req1 := claude.QueryRequest{
		Prompt:    "Job with session 1",
		SessionID: "claude-session-1",
	}

	req2 := claude.QueryRequest{
		Prompt:    "Job with session 2",
		SessionID: "claude-session-2",
	}

	jobID1, err1 := manager.StartJob(req1)
	jobID2, err2 := manager.StartJob(req2)

	assert.NoError(t, err1, "異なるセッションでの並行実行はエラーにならないべき")
	assert.NoError(t, err2, "異なるセッションでの並行実行はエラーにならないべき")
	assert.NotEmpty(t, jobID1)
	assert.NotEmpty(t, jobID2)
}

func TestSessionConflictCleanup(t *testing.T) {
	mockAPI := &mockAPIExecutor{
		responses: make(map[string]*claude.QueryResponse),
	}

	// セッションストレージのモックを作成
	tempDir := t.TempDir()
	sessionStorage, err := talk.NewStorage(tempDir)
	require.NoError(t, err)

	manager := NewManager(mockAPI, sessionStorage)

	// テスト用セッションを作成（既存のClaude Codeセッション付き）
	existingClaudeSessionID := "existing-claude-session-123"
	session := &talk.Session{
		ID:                  "ta1234567890abcdef",
		ClaudeCodeSessionID: existingClaudeSessionID,
		WorkingDir:          "/tmp",
		CreatedAt:           time.Now(),
		LastActivity:        time.Now(),
	}
	err = sessionStorage.SaveSession(session)
	require.NoError(t, err)

	// セッション競合エラーを返すモックを設定
	mockAPI.responses["session conflict"] = &claude.QueryResponse{
		Type:    "error",
		Subtype: "session_in_use",
		IsError: true,
		Error:   "Session is already in use by another process",
	}

	// セッション競合が発生するリクエスト
	req := claude.QueryRequest{
		Prompt:           "session conflict",
		GuidaraSessionID: "ta1234567890abcdef",
		SessionID:        existingClaudeSessionID,
	}

	jobID, err := manager.StartJob(req)
	require.NoError(t, err)

	// ジョブが完了するまで待つ
	var job *Job
	for attempt := 0; attempt < 50; attempt++ {
		var err error
		job, err = manager.GetJobStatus(jobID)
		if err == nil && job != nil && (job.Status == StatusFailed || job.Status == StatusCompleted) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	// ジョブが失敗していることを確認
	require.NotNil(t, job, "Job should not be nil")
	assert.Equal(t, StatusFailed, job.Status)

	// ジョブのResultからエラー詳細を確認
	require.NotNil(t, job.Result, "Job result should not be nil")
	assert.True(t, job.Result.IsError)
	assert.Equal(t, "session_in_use", job.Result.Subtype)

	// 新しい実装では--resumeを使用するため、session_in_useエラーは発生しないはず
	// ただし、このテストでは意図的にsession_in_useエラーをシミュレートしているため、
	// セッションIDは変更されない（エラー時はセッション更新は行われない）
	updatedSession, err := sessionStorage.LoadSession("ta1234567890abcdef")
	assert.NoError(t, err)
	assert.Equal(t, existingClaudeSessionID, updatedSession.ClaudeCodeSessionID, "Claude Code session ID should remain unchanged on error")
}
