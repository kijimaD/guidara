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
)

// モックAPIエグゼキューター
type mockAPIExecutor struct {
	mockResponse   *claude.QueryResponse
	mockError      error
	executionDelay time.Duration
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
