package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"guidara/internal/config"
)

// APIExecutorInterface defines the interface for Claude API execution
type APIExecutorInterface interface {
	ExecuteWithTimeout(req QueryRequest, timeout time.Duration) (*QueryResponse, error)
	ValidateSessionID(sessionID string) bool
}

// APIExecutor handles non-interactive Claude Code execution
type APIExecutor struct {
	config         *config.Config
	sessionMux     sync.Mutex
	activeSessions map[string]bool
}

// NewAPIExecutor creates a new API executor
func NewAPIExecutor(cfg *config.Config) *APIExecutor {
	return &APIExecutor{
		config:         cfg,
		activeSessions: make(map[string]bool),
	}
}

// QueryRequest represents a request to Claude Code API
type QueryRequest struct {
	Prompt       string `json:"prompt" binding:"required"`
	WorkingDir   string `json:"workingDir,omitempty"`
	SessionID    string `json:"sessionId,omitempty"`
	Continue     bool   `json:"continue,omitempty"`
	Model        string `json:"model,omitempty"`
	OutputFormat string `json:"outputFormat,omitempty"` // "text", "json", "stream-json"
}

// QueryResponse represents Claude Code API response
type QueryResponse struct {
	Type              string                   `json:"type"`
	Subtype           string                   `json:"subtype"`
	IsError           bool                     `json:"is_error"`
	DurationMs        int                      `json:"duration_ms"`
	DurationApiMs     int                      `json:"duration_api_ms"`
	NumTurns          int                      `json:"num_turns"`
	Result            string                   `json:"result"`
	SessionID         string                   `json:"session_id"`
	TotalCostUsd      float64                  `json:"total_cost_usd"`
	Usage             map[string]interface{}   `json:"usage"`
	PermissionDenials []map[string]interface{} `json:"permission_denials"`
	UUID              string                   `json:"uuid"`
	Error             string                   `json:"error,omitempty"` // For execution errors
}

// Execute runs Claude Code in non-interactive mode with session management
func (e *APIExecutor) Execute(ctx context.Context, req QueryRequest) (*QueryResponse, error) {
	// Handle session locking for session ID continuation
	if req.SessionID != "" {
		e.sessionMux.Lock()
		defer e.sessionMux.Unlock()

		// Check if session is currently active
		if e.activeSessions[req.SessionID] {
			return &QueryResponse{
				Type:    "error",
				Subtype: "session_busy",
				IsError: true,
				Error:   "Session is currently busy. Please wait or use a different session.",
			}, nil
		}

		// Mark session as active
		e.activeSessions[req.SessionID] = true
		defer func() {
			delete(e.activeSessions, req.SessionID)
		}()
	}

	// Determine command path
	cmdPath := e.config.ClaudeCodeCommand
	if e.config.ClaudeCodePath != "" {
		cmdPath = filepath.Join(e.config.ClaudeCodePath, e.config.ClaudeCodeCommand)
	}

	// Build command arguments
	args := []string{"--print", "--output-format", "json"}

	// Add session management
	if req.SessionID != "" {
		// Use --resume for existing sessions
		args = append(args, "--resume", req.SessionID)
	} else if req.Continue {
		// Use --continue for general continuation
		args = append(args, "--continue")
	}

	// Add model if specified
	if req.Model != "" {
		args = append(args, "--model", req.Model)
	}

	// Add bypass permissions for non-interactive mode
	args = append(args, "--dangerously-skip-permissions")

	// Add the prompt
	args = append(args, req.Prompt)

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

	// Log the command being executed for debugging
	fmt.Printf("Executing command: %s %v in directory: %s\n", cmdPath, args, cmd.Dir)

	// Execute command and capture output
	output, err := cmd.Output()
	if err != nil {
		// Try to get stderr for more context
		if exitError, ok := err.(*exec.ExitError); ok {
			stderr := string(exitError.Stderr)
			// Check if it's the "already in use" error and provide better feedback
			if strings.Contains(stderr, "Session ID") && strings.Contains(stderr, "already in use") {
				return &QueryResponse{
					Type:    "error",
					Subtype: "session_in_use",
					IsError: true,
					Error:   "Session is already in use by another process. Please wait or start a new session.",
				}, nil
			}
			return &QueryResponse{
				Type:    "error",
				Subtype: "execution_error",
				IsError: true,
				Error:   fmt.Sprintf("command failed: %v, stderr: %s", err, stderr),
			}, nil
		}
		return nil, fmt.Errorf("failed to execute Claude Code: %w", err)
	}

	// Parse JSON response
	var response QueryResponse
	if err := json.Unmarshal(output, &response); err != nil {
		// If JSON parsing fails, return raw output
		return &QueryResponse{
			Type:    "result",
			Subtype: "text_response",
			IsError: false,
			Result:  string(output),
		}, nil
	}

	return &response, nil
}

// ExecuteWithTimeout runs Claude Code with a timeout
func (e *APIExecutor) ExecuteWithTimeout(req QueryRequest, timeout time.Duration) (*QueryResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return e.Execute(ctx, req)
}

// GetSessions lists available sessions (if Claude Code supports it)
func (e *APIExecutor) GetSessions(ctx context.Context, workingDir string) ([]string, error) {
	// This would require Claude Code to support listing sessions
	// For now, return empty list as this feature may not be available
	return []string{}, nil
}

// ValidateSessionID checks if a session ID is valid UUID format
func (e *APIExecutor) ValidateSessionID(sessionID string) bool {
	if sessionID == "" {
		return true // Empty is valid (means new session)
	}

	// Basic UUID format validation
	parts := strings.Split(sessionID, "-")
	if len(parts) != 5 {
		return false
	}

	expectedLengths := []int{8, 4, 4, 4, 12}
	for i, part := range parts {
		if len(part) != expectedLengths[i] {
			return false
		}
	}

	return true
}
