package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"guidara/internal/config"
	"guidara/internal/logger"
)

// APIExecutorInterface defines the interface for Claude API execution
type APIExecutorInterface interface {
	Execute(ctx context.Context, req QueryRequest) (*QueryResponse, error)
	ExecuteWithTimeout(req QueryRequest, timeout time.Duration) (*QueryResponse, error)
	ValidateSessionID(sessionID string) bool
}

// APIExecutor handles non-interactive Claude Code execution
type APIExecutor struct {
	config *config.Config
}

// NewAPIExecutor creates a new API executor
func NewAPIExecutor(cfg *config.Config) *APIExecutor {
	return &APIExecutor{
		config: cfg,
	}
}

// QueryRequest represents a request to Claude Code API
type QueryRequest struct {
	Prompt           string `json:"prompt" binding:"required"`
	WorkingDir       string `json:"workingDir,omitempty"`
	SessionID        string `json:"sessionId,omitempty"`        // Claude Code session ID
	GuidaraSessionID string `json:"guidaraSessionId,omitempty"` // Original Guidara session ID
	JobID            string `json:"jobId,omitempty"`            // Job ID for logging
	Continue         bool   `json:"continue,omitempty"`
	Model            string `json:"model,omitempty"`
	OutputFormat     string `json:"outputFormat,omitempty"` // "text", "json", "stream-json"
	Dangerous        bool   `json:"dangerous,omitempty"`    // Enable dangerous operations
	IsFirstTurn      bool   `json:"isFirstTurn,omitempty"`  // 初回会話かどうか（初回: --session-id, 継続: --resume）
}

// QueryResponse represents Claude Code API response
type QueryResponse struct {
	Type              string                   `json:"type"`
	Subtype           string                   `json:"subtype"`
	IsError           bool                     `json:"is_error"`
	DurationMs        int                      `json:"duration_ms"`
	DurationAPIMs     int                      `json:"duration_api_ms"`
	NumTurns          int                      `json:"num_turns"`
	Result            string                   `json:"result"`
	SessionID         string                   `json:"session_id"`
	Usage             map[string]interface{}   `json:"usage"`
	PermissionDenials []map[string]interface{} `json:"permission_denials"`
	UUID              string                   `json:"uuid"`
	Error             string                   `json:"error,omitempty"` // For execution errors
}

// Execute runs Claude Code in non-interactive mode
func (e *APIExecutor) Execute(ctx context.Context, req QueryRequest) (*QueryResponse, error) {

	// Determine command path
	cmdPath := e.config.ClaudeCodeCommand
	if e.config.ClaudeCodePath != "" {
		cmdPath = filepath.Join(e.config.ClaudeCodePath, e.config.ClaudeCodeCommand)
	}

	// Build command arguments
	args := []string{"--print", "--output-format", "json"}

	// Claude Codeセッション管理のロジック
	//
	// Claude Codeのセッション管理には以下の特徴がある:
	// 1. --session-id: 初回実行時に新しいセッションを作成、再実行時に"already in use"エラー
	// 2. --resume: 会話履歴を継続しつつ新しいセッションIDを生成、初回は会話がないためエラー
	//
	// そのため、Guidaraでは以下の戦略を采用:
	// - 初回: --session-id でセッションを作成
	// - 2回目以降: --resume で会話履歴を継続
	// - Guidaraサーバが事前にUUIDを生成してtalkファイルに保存
	if req.SessionID != "" {
		if req.IsFirstTurn {
			// 初回会話: --session-id で新しいセッションを作成
			// Guidaraサーバが事前生成したUUIDを使用
			args = append(args, "--session-id", req.SessionID)
		} else {
			// 2回目以降: --resume で会話履歴を継続
			// Claude Codeは内部で新しいセッションIDを生成するが、
			// 会話履歴は元のセッションから継続される
			args = append(args, "--resume", req.SessionID)
		}
	} else if req.Continue {
		// TODO: 常にID指定してあるはずなのでここは到達しない。削除する
		// 一般的な継続: 特定セッションIDを指定しない場合
		// 最新のセッションを継続
		args = append(args, "--resume", req.SessionID)
	}

	// Add model if specified
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}

	// Add dangerous flag if requested
	if req.Dangerous {
		args = append(args, "--dangerously-skip-permissions")
	}

	// Enhance prompt to ensure output is displayed
	enhancedPrompt := enhancePromptForOutput(req.Prompt)

	// Add the enhanced prompt
	args = append(args, enhancedPrompt)

	// Create command
	cmd := exec.CommandContext(ctx, cmdPath, args...)

	// Set working directory
	if req.WorkingDir != "" {
		if !filepath.IsAbs(req.WorkingDir) {
			return nil, fmt.Errorf("working directory must be absolute path: %s", req.WorkingDir)
		}
		cmd.Dir = req.WorkingDir
	}

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"TERM=xterm-256color",
		"FORCE_COLOR=1",
		"COLORTERM=truecolor",
	)

	// Create command execution log entry
	startTime := time.Now()
	commandLog := logger.CommandExecutionLog{
		Command:    cmdPath,
		Args:       args,
		WorkingDir: req.WorkingDir,
		SessionID:  req.GuidaraSessionID, // Guidara session ID (talk ID)
		JobID:      req.JobID,            // Job ID
		StartTime:  startTime,
		Environment: map[string]string{
			"TERM":        "xterm-256color",
			"FORCE_COLOR": "1",
			"COLORTERM":   "truecolor",
		},
	}

	// Log command start
	logger.LogCommandStart(commandLog)

	// Execute command and capture both stdout and stderr
	output, err := cmd.CombinedOutput()

	// Complete the command log with execution results
	endTime := time.Now()
	commandLog.EndTime = endTime
	commandLog.Duration = endTime.Sub(startTime)
	commandLog.OutputSize = len(output)
	commandLog.Success = (err == nil)

	// Raw output will be logged by jobs manager with conversation details

	if err != nil {
		// Handle different types of execution errors
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode := exitError.ExitCode()
			commandLog.ExitCode = exitCode
			commandLog.Error = exitError.Error()
			stderr := string(output) // CombinedOutput includes both stdout and stderr

			// Log command completion with error
			logger.LogCommandComplete(commandLog)

			// Check for specific error patterns
			// --resumeを使用している場合、このエラーは発生しないはず
			if strings.Contains(stderr, "Session ID") && strings.Contains(stderr, "already in use") {
				return &QueryResponse{
					Type:    "error",
					Subtype: "session_in_use",
					IsError: true,
					Error:   "Session is already in use by another process. This should not happen with --resume option.",
				}, nil
			}

			// --resumeで無効なセッションIDを指定した場合
			if strings.Contains(stderr, "Session not found") || strings.Contains(stderr, "Invalid session") {
				return &QueryResponse{
					Type:    "error",
					Subtype: "session_not_found",
					IsError: true,
					Error:   "Session not found. Starting a new conversation.",
				}, nil
			}

			// Handle process killed by system (OOM, timeout, etc.)
			if strings.Contains(err.Error(), "killed") || exitCode == -1 {
				return &QueryResponse{
					Type:    "error",
					Subtype: "process_killed",
					IsError: true,
					Error:   fmt.Sprintf("Claude Code process was terminated (exit code: %d). This may be due to memory limits or system constraints. Output: %s", exitCode, stderr),
				}, nil
			}

			// General execution error
			return &QueryResponse{
				Type:    "error",
				Subtype: "execution_error",
				IsError: true,
				Error:   fmt.Sprintf("command failed (exit code: %d): %v, output: %s", exitCode, err, stderr),
			}, nil
		}

		// Context timeout or other error
		commandLog.Error = err.Error()
		logger.LogCommandComplete(commandLog)

		return &QueryResponse{
			Type:    "error",
			Subtype: "system_error",
			IsError: true,
			Error:   fmt.Sprintf("failed to execute Claude Code: %v", err),
		}, nil
	}

	// Log successful command completion
	commandLog.ExitCode = 0
	logger.LogCommandComplete(commandLog)

	// Parse JSON response
	var response QueryResponse
	if err := json.Unmarshal(output, &response); err != nil {
		// JSON parsing failed, will be logged by jobs manager
		// If JSON parsing fails, return raw output
		return &QueryResponse{ //nolint:nilerr
			Type:    "result",
			Subtype: "text_response",
			IsError: false,
			Result:  string(output),
		}, nil
	}

	// Response details will be logged by jobs manager
	return &response, nil
}

// ExecuteWithTimeout runs Claude Code with a timeout
func (e *APIExecutor) ExecuteWithTimeout(req QueryRequest, timeout time.Duration) (*QueryResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return e.Execute(ctx, req)
}

// GetSessions lists available sessions (if Claude Code supports it)
func (e *APIExecutor) GetSessions(_ context.Context, _ string) ([]string, error) {
	// This would require Claude Code to support listing sessions
	// For now, return empty list as this feature may not be available
	return []string{}, nil
}

// ValidateSessionID checks if a talk ID is valid format ("ta" + 16 hex characters)
func (e *APIExecutor) ValidateSessionID(sessionID string) bool {
	if sessionID == "" {
		return true // Empty is valid (means new session)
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

// enhancePromptForOutput adds a suffix to ensure Claude Code displays output
func enhancePromptForOutput(prompt string) string {
	// Skip enhancement if the prompt already contains display instructions
	lowerPrompt := strings.ToLower(prompt)
	if strings.Contains(lowerPrompt, "表示") || strings.Contains(lowerPrompt, "出力") ||
		strings.Contains(lowerPrompt, "show") || strings.Contains(lowerPrompt, "print") ||
		strings.Contains(lowerPrompt, "display") {
		return prompt
	}

	// Simply add newline and display instruction at the end
	return prompt + "\n\n結果は標準出力してください"
}
