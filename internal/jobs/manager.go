// Package jobs provides async job management for Claude Code queries
package jobs

import (
	"context"
	"fmt"
	"sync"
	"time"

	"guidara/internal/claude"
	"guidara/internal/logger"
	"guidara/internal/talk"
)

// JobStatus represents the current status of a job
type JobStatus string

const (
	// StatusPending indicates a job is waiting to be executed
	StatusPending JobStatus = "pending"
	// StatusRunning indicates a job is currently being executed
	StatusRunning JobStatus = "running"
	// StatusCompleted indicates a job has finished successfully
	StatusCompleted JobStatus = "completed"
	// StatusFailed indicates a job has failed with an error
	StatusFailed JobStatus = "failed"
)

// Job represents an async Claude Code query job
type Job struct {
	ID          string                `json:"jobId"`
	Status      JobStatus             `json:"status"`
	CreatedAt   time.Time             `json:"createdAt"`
	StartedAt   *time.Time            `json:"startedAt,omitempty"`
	CompletedAt *time.Time            `json:"completedAt,omitempty"`
	SessionID   string                `json:"sessionId,omitempty"`
	Request     claude.QueryRequest   `json:"-"` // 結果には含めない
	Result      *claude.QueryResponse `json:"-"` // 別途取得する
	Error       string                `json:"error,omitempty"`
	Progress    *Progress             `json:"progress,omitempty"`
	ctx         context.Context       `json:"-"`
	cancel      context.CancelFunc    `json:"-"`
}

// Progress represents job progress information
type Progress struct {
	Message    string `json:"message"`
	Percentage int    `json:"percentage,omitempty"`
}

// Manager manages async job execution
type Manager struct {
	claudeAPI      claude.APIExecutorInterface
	sessionStorage *talk.Storage
	jobs           map[string]*Job
	mutex          sync.RWMutex
	// ジョブの自動クリーンアップ（完了から1時間後）
	cleanupInterval time.Duration
	resultTTL       time.Duration
}

// NewManager creates a new job manager
func NewManager(claudeAPI claude.APIExecutorInterface, sessionStorage *talk.Storage) *Manager {
	manager := &Manager{
		claudeAPI:       claudeAPI,
		sessionStorage:  sessionStorage,
		jobs:            make(map[string]*Job),
		cleanupInterval: 10 * time.Minute, // 10分おきにクリーンアップ
		resultTTL:       1 * time.Hour,    // 1時間後に結果を削除
	}

	// バックグラウンドでクリーンアップを実行
	go manager.startCleanup()

	return manager
}

// StartJob starts a new async job and returns the job ID
func (m *Manager) StartJob(req claude.QueryRequest) (string, error) {
	// 同一Claude Codeセッションで実行中のジョブがあるかチェック
	if req.SessionID != "" {
		if runningJobID := m.findRunningJobByClaudeSession(req.SessionID); runningJobID != "" {
			return "", fmt.Errorf("claude Code session '%s' is already in use by job '%s'", req.SessionID, runningJobID)
		}
	}

	jobID := m.generateJobID()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)

	job := &Job{
		ID:        jobID,
		Status:    StatusPending,
		CreatedAt: time.Now(),
		Request:   req,
		SessionID: req.GuidaraSessionID, // talkIDを使用
		ctx:       ctx,
		cancel:    cancel,
	}

	m.mutex.Lock()
	m.jobs[jobID] = job
	m.mutex.Unlock()

	// ジョブ開始をログに記録
	logger.LogJobStart(jobID, req.GuidaraSessionID, req.Prompt, req.WorkingDir)

	// バックグラウンドでジョブを実行
	go m.executeJob(job)

	return jobID, nil
}

// GetJobStatus returns the current status of a job
func (m *Manager) GetJobStatus(jobID string) (*Job, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	job, exists := m.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}

	// Progress情報を設定
	if job.Status == StatusRunning && job.Progress == nil {
		job.Progress = &Progress{
			Message: "Claude Codeクエリを実行中...",
		}
	}

	return job, nil
}

// GetJobResult returns the result of a completed job
func (m *Manager) GetJobResult(jobID string) (*claude.QueryResponse, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	job, exists := m.jobs[jobID]
	if !exists {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}

	if job.Status != StatusCompleted {
		return nil, fmt.Errorf("job not completed yet: %s", job.Status)
	}

	if job.Result == nil {
		return nil, fmt.Errorf("job result no longer available")
	}

	return job.Result, nil
}

// CancelJob cancels a running job
func (m *Manager) CancelJob(jobID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	job, exists := m.jobs[jobID]
	if !exists {
		return fmt.Errorf("job not found: %s", jobID)
	}

	if job.Status == StatusCompleted || job.Status == StatusFailed {
		return fmt.Errorf("job already finished")
	}

	if job.cancel != nil {
		job.cancel()
	}

	job.Status = StatusFailed
	job.Error = "Job cancelled by user"
	now := time.Now()
	job.CompletedAt = &now

	return nil
}

// executeJob executes a job in the background
func (m *Manager) executeJob(job *Job) {
	// ジョブを実行中にマーク
	m.mutex.Lock()
	job.Status = StatusRunning
	now := time.Now()
	job.StartedAt = &now
	m.mutex.Unlock()

	// デバッグ: リクエスト内容を確認
	fmt.Printf("[DEBUG] Job %s - TalkID: %s, ClaudeSessionID: %s\n",
		job.ID, job.Request.GuidaraSessionID, job.Request.SessionID)

	// ジョブIDをリクエストに設定
	job.Request.JobID = job.ID

	// Claude Code APIを実行
	result, err := m.claudeAPI.Execute(job.ctx, job.Request)

	m.mutex.Lock()
	defer m.mutex.Unlock()

	completedAt := time.Now()
	job.CompletedAt = &completedAt
	duration := completedAt.Sub(*job.StartedAt)

	// ジョブ完了をログに記録
	var errorMsg string
	success := true

	if err != nil {
		success = false
		// コンテキストキャンセルをチェック
		if job.ctx.Err() == context.Canceled {
			job.Status = StatusFailed
			job.Error = "Job cancelled"
			errorMsg = "Job cancelled"
		} else if job.ctx.Err() == context.DeadlineExceeded {
			job.Status = StatusFailed
			job.Error = "Job timed out"
			errorMsg = "Job timed out"
		} else {
			job.Status = StatusFailed
			job.Error = err.Error()
			errorMsg = err.Error()
		}
	} else {
		job.Status = StatusCompleted
		job.Result = result
		if result.IsError {
			job.Status = StatusFailed
			job.Error = result.Error
			success = false
			errorMsg = result.Error

			// セッション競合エラーの場合のログ出力
			// 現在の実装では--resumeを使用するため、このエラーは発生しないはず
			if result.Subtype == "session_in_use" && job.Request.GuidaraSessionID != "" {
				fmt.Printf("[WARNING] Session conflict for talk %s with Claude session %s\n",
					job.Request.GuidaraSessionID, job.Request.SessionID)
			}
		}

		// Claude CodeセッションID管理
		//
		// Claude Codeの--resumeは新しいセッションIDを生成しつつ会話履歴を継続する
		// この新しいセッションIDを次回の--resumeで使用する必要がある
		if result.SessionID != "" && job.Request.SessionID != "" && result.SessionID != job.Request.SessionID {
			fmt.Printf("[INFO] Claude returned new session ID %s (was %s), updating session storage\n",
				result.SessionID, job.Request.SessionID)

			// セッションストレージでClaude CodeセッションIDを更新
			if job.SessionID != "" && m.sessionStorage != nil {
				if err := m.sessionStorage.UpdateClaudeCodeSessionID(job.SessionID, result.SessionID); err != nil {
					logger.LogError("Failed to update Claude Code session ID", fmt.Errorf("sessionId: %s, newClaudeSessionId: %s, error: %v", job.SessionID, result.SessionID, err))
				}
			}
		}
	}

	// ジョブ完了をログに記録
	logger.LogJobComplete(job.ID, duration, success, errorMsg)

	// 詳細な会話ログを記録（成功時または有用な結果がある場合）
	if result != nil {
		convLog := logger.ConversationLog{
			SessionID:    job.SessionID,
			JobID:        job.ID,
			Prompt:       job.Request.Prompt,
			Response:     result.Result,
			Duration:     result.DurationMs,
			IsError:      result.IsError,
			ErrorMessage: result.Error,
			WorkingDir:   job.Request.WorkingDir,
			Model:        job.Request.Model,
			NumTurns:     result.NumTurns,
		}

		// Token使用量を設定（存在する場合）
		if result.Usage != nil {
			if inputTokens, ok := result.Usage["input_tokens"].(int); ok {
				convLog.TokenUsage.InputTokens = inputTokens
			}
			if outputTokens, ok := result.Usage["output_tokens"].(int); ok {
				convLog.TokenUsage.OutputTokens = outputTokens
			}
		}

		logger.LogConversation(convLog)

		// セッションストレージに会話履歴を保存（セッションIDがある場合のみ）
		if job.SessionID != "" && m.sessionStorage != nil {
			// セッションが存在するかチェック
			if !m.sessionStorage.SessionExists(job.SessionID) {
				// セッションが存在しない場合は新規作成
				now := time.Now()
				newSession := &talk.Session{
					ID:                  job.SessionID,
					WorkingDir:          job.Request.WorkingDir,
					ConversationHistory: []talk.ConversationTurn{},
					CreatedAt:           now,
					LastActivity:        now,
					TotalTurns:          0,
				}

				if err := m.sessionStorage.SaveSession(newSession); err != nil {
					logger.LogError("Failed to create new session", fmt.Errorf("sessionId: %s, error: %v", job.SessionID, err))
				}
			}

			// 会話ターンを作成
			turn := talk.ConversationTurn{
				ID:         fmt.Sprintf("turn-%s", job.ID),
				Prompt:     job.Request.Prompt,
				Response:   result.Result,
				Timestamp:  *job.StartedAt,
				DurationMs: result.DurationMs,
				Usage:      result.Usage,
			}

			// エラーメッセージを設定
			if result.IsError {
				turn.Error = &result.Error
			}

			// セッションストレージに会話ターンを追加
			if err := m.sessionStorage.AddConversationTurn(job.SessionID, turn); err != nil {
				logger.LogError("Failed to save conversation turn to session storage", fmt.Errorf("sessionId: %s, turnId: %s, error: %v", job.SessionID, turn.ID, err))
			}
		}
	}

	// Progress情報をクリア
	job.Progress = nil
}

// generateJobID generates a unique job ID
func (m *Manager) generateJobID() string {
	return fmt.Sprintf("job-%d-%d", time.Now().UnixNano(), len(m.jobs))
}

// startCleanup starts the background cleanup routine
func (m *Manager) startCleanup() {
	ticker := time.NewTicker(m.cleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		m.cleanup()
	}
}

// cleanup removes old completed jobs
func (m *Manager) cleanup() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	now := time.Now()
	toDelete := make([]string, 0)

	for jobID, job := range m.jobs {
		// 完了したジョブで、TTLを超えているものを削除
		if (job.Status == StatusCompleted || job.Status == StatusFailed) &&
			job.CompletedAt != nil &&
			now.Sub(*job.CompletedAt) > m.resultTTL {
			toDelete = append(toDelete, jobID)
		}
	}

	for _, jobID := range toDelete {
		if job := m.jobs[jobID]; job != nil && job.cancel != nil {
			job.cancel()
		}
		delete(m.jobs, jobID)
	}

	if len(toDelete) > 0 {
		fmt.Printf("Cleaned up %d old jobs\n", len(toDelete))
	}
}

// GetJobCount returns the current number of jobs
func (m *Manager) GetJobCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.jobs)
}

// findRunningJobByClaudeSession finds a running job that uses the specified Claude Code session ID
func (m *Manager) findRunningJobByClaudeSession(claudeSessionID string) string {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for jobID, job := range m.jobs {
		// 実行中またはペンディング状態のジョブをチェック
		if (job.Status == StatusPending || job.Status == StatusRunning) &&
			job.Request.SessionID == claudeSessionID {
			return jobID
		}
	}
	return ""
}
