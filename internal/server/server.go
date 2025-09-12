// Package server provides HTTP server functionality for Guidara
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"guidara/internal/claude"
	"guidara/internal/config"
	"guidara/internal/generated"
	"guidara/internal/jobs"
	"guidara/internal/logger"
	"guidara/internal/talk"
)

const (
	// defaultWorkingDir is the fallback working directory
	defaultWorkingDir = "/tmp"
)

// DirectoryEntry represents a directory entry
type DirectoryEntry struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	IsDir    bool   `json:"isDir"`
	Modified string `json:"modified"`
}

// DirectoryListResponse represents the response for directory listing
type DirectoryListResponse struct {
	BaseDirectory string           `json:"baseDirectory"`
	CurrentPath   string           `json:"currentPath"`
	Directories   []DirectoryEntry `json:"directories"`
	Error         *string          `json:"error,omitempty"`
}

// Server represents the HTTP server
type Server struct {
	cfg            *config.Config
	Router         *gin.Engine
	claudeAPI      claude.APIExecutorInterface
	sessionStorage *talk.Storage
}

// Impl implements the generated ServerInterface
type Impl struct {
	cfg            *config.Config
	claudeAPI      claude.APIExecutorInterface
	jobManager     *jobs.Manager
	sessionStorage *talk.Storage
}

// NewServerImpl creates a new server implementation
func NewServerImpl(cfg *config.Config, sessionStorage *talk.Storage) *Impl {
	claudeAPI := claude.NewAPIExecutor(cfg)
	return &Impl{
		cfg:            cfg,
		claudeAPI:      claudeAPI,
		jobManager:     jobs.NewManager(claudeAPI, sessionStorage),
		sessionStorage: sessionStorage,
	}
}

// NewServerImplWithAPI creates a server implementation with a custom API executor (for testing)
func NewServerImplWithAPI(cfg *config.Config, api claude.APIExecutorInterface, sessionStorage *talk.Storage) *Impl {
	return &Impl{
		cfg:            cfg,
		claudeAPI:      api,
		jobManager:     jobs.NewManager(api, sessionStorage),
		sessionStorage: sessionStorage,
	}
}

// NewGin creates a new Gin server with the provided configuration
func NewGin(cfg *config.Config, sessionStorage *talk.Storage) *Server {
	return NewGinWithAPI(cfg, claude.NewAPIExecutor(cfg), sessionStorage)
}

// NewGinWithAPI creates a new Gin server with a custom API executor (for testing)
func NewGinWithAPI(cfg *config.Config, claudeAPI claude.APIExecutorInterface, sessionStorage *talk.Storage) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(CORSMiddleware())
	router.Use(customLoggerMiddleware())
	router.Use(gin.Recovery())

	server := &Server{
		cfg:            cfg,
		Router:         router,
		claudeAPI:      claudeAPI,
		sessionStorage: sessionStorage,
	}

	// Create server implementation with the provided API
	serverImpl := NewServerImplWithAPI(cfg, claudeAPI, sessionStorage)

	// Register generated handlers
	generated.RegisterHandlers(router, serverImpl)

	// Add custom directory listing endpoint
	router.GET("/api/directories", server.handleDirectoryList)

	// Serve favicon files first (before other routes)
	router.StaticFile("/favicon.ico", "./internal/server/dist/favicon.ico")
	router.StaticFile("/favicon.svg", "./internal/server/dist/favicon.svg")

	// Serve Vite built frontend
	router.Static("/assets", "./internal/server/dist/assets")
	router.StaticFile("/", "./internal/server/dist/index.html")

	// Fallback for SPA routing
	router.NoRoute(func(c *gin.Context) {
		c.File("./internal/server/dist/index.html")
	})

	return server
}

// Start starts the HTTP server
func (s *Server) Start(_ context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	return http.ListenAndServe(addr, s.Router)
}

// ClaudeQueryAsync implements the generated ServerInterface for async Claude API queries
func (s *Impl) ClaudeQueryAsync(c *gin.Context) {
	var req generated.ClaudeQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: err.Error(),
		})
		return
	}

	// Validate and convert request
	claudeReq, err := s.validateAndConvertRequest(req)
	if err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: err.Error(),
		})
		return
	}

	// Start async job
	jobID, err := s.jobManager.StartJob(claudeReq)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: err.Error(),
		})
		return
	}

	// Return job info
	response := generated.AsyncJobResponse{
		JobId:     jobID,
		Status:    generated.AsyncJobResponseStatusPending,
		CreatedAt: time.Now(),
	}

	if claudeReq.GuidaraSessionID != "" {
		response.TalkId = &claudeReq.GuidaraSessionID
	}

	c.JSON(202, response)
}

// ClaudeJobStatus implements the generated ServerInterface for job status queries
func (s *Impl) ClaudeJobStatus(c *gin.Context, jobID string) {
	job, err := s.jobManager.GetJobStatus(jobID)
	if err != nil {
		c.JSON(404, generated.ApiError{
			Error:   "not_found",
			Message: err.Error(),
		})
		return
	}

	// Convert job status
	var status generated.JobStatusResponseStatus
	switch job.Status {
	case jobs.StatusPending:
		status = generated.JobStatusResponseStatusPending
	case jobs.StatusRunning:
		status = generated.JobStatusResponseStatusRunning
	case jobs.StatusCompleted:
		status = generated.JobStatusResponseStatusCompleted
	case jobs.StatusFailed:
		status = generated.JobStatusResponseStatusFailed
	}

	response := generated.JobStatusResponse{
		JobId:     job.ID,
		Status:    status,
		CreatedAt: job.CreatedAt,
	}

	if job.StartedAt != nil {
		response.StartedAt = job.StartedAt
	}
	if job.CompletedAt != nil {
		response.CompletedAt = job.CompletedAt
	}
	if job.SessionID != "" {
		response.TalkId = &job.SessionID
	}
	if job.Progress != nil {
		response.Progress = &struct {
			Message    *string `json:"message,omitempty"`
			Percentage *int    `json:"percentage,omitempty"`
		}{
			Message: &job.Progress.Message,
		}
		if job.Progress.Percentage > 0 {
			response.Progress.Percentage = &job.Progress.Percentage
		}
	}
	if job.Error != "" {
		response.Error = &job.Error
	}

	c.JSON(200, response)
}

// ClaudeJobResult implements the generated ServerInterface for job result queries
func (s *Impl) ClaudeJobResult(c *gin.Context, jobID string) {
	result, err := s.jobManager.GetJobResult(jobID)
	if err != nil {
		if err.Error() == "job result no longer available" {
			c.JSON(410, generated.ApiError{
				Error:   "gone",
				Message: "Job result no longer available",
			})
		} else {
			c.JSON(404, generated.ApiError{
				Error:   "not_found",
				Message: err.Error(),
			})
		}
		return
	}

	// Convert response
	genResponse := s.convertResponse(result)
	c.JSON(200, genResponse)
}

// validateAndConvertRequest validates the request and converts it to internal format
func (s *Impl) validateAndConvertRequest(req generated.ClaudeQueryRequest) (claude.QueryRequest, error) {
	// Validate required fields
	if req.Prompt == "" {
		return claude.QueryRequest{}, fmt.Errorf("prompt is required")
	}

	// Convert to internal request
	claudeReq := claude.QueryRequest{
		Prompt: req.Prompt,
	}

	if req.WorkingDir != nil {
		claudeReq.WorkingDir = *req.WorkingDir
	}
	if req.TalkId != nil {
		// The talkID from frontend is Guidara session ID
		// We need to get the corresponding Claude Code session ID from storage
		guidaraSessionID := *req.TalkId
		fmt.Printf("[DEBUG] validateAndConvertRequest - GuidaraSessionID: %s\n", guidaraSessionID)

		if guidaraSessionID != "" && s.sessionStorage != nil {
			if session, err := s.sessionStorage.LoadSession(guidaraSessionID); err == nil {
				// Use Claude Code session ID if available
				if session.ClaudeCodeSessionID != nil && *session.ClaudeCodeSessionID != "" {
					claudeReq.SessionID = *session.ClaudeCodeSessionID
					fmt.Printf("[DEBUG] Found Claude session ID: %s for Guidara session %s\n",
						*session.ClaudeCodeSessionID, guidaraSessionID)
				} else {
					fmt.Printf("[DEBUG] No Claude session ID found for Guidara session %s\n", guidaraSessionID)
				}
			} else {
				fmt.Printf("[DEBUG] Failed to load session %s: %v\n", guidaraSessionID, err)
			}
		}
		// Store the original Guidara session ID for later use
		claudeReq.GuidaraSessionID = guidaraSessionID
	}
	if req.OutputFormat != nil {
		claudeReq.OutputFormat = string(*req.OutputFormat)
	}
	if req.Model != nil {
		claudeReq.Model = *req.Model
	}
	if req.Continue != nil {
		claudeReq.Continue = *req.Continue
	}

	// Validate Guidara session ID format if provided (原本のリクエスト)
	if req.TalkId != nil && *req.TalkId != "" {
		if !s.claudeAPI.ValidateSessionID(*req.TalkId) {
			return claude.QueryRequest{}, fmt.Errorf("invalid session ID format")
		}
	}

	// Set defaults
	s.setDefaults(&claudeReq)

	return claudeReq, nil
}

// setDefaults sets default values for the request
func (s *Impl) setDefaults(req *claude.QueryRequest) {
	// Set default output format
	if req.OutputFormat == "" {
		req.OutputFormat = "json"
	}

	// Set default working directory
	if req.WorkingDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			req.WorkingDir = cwd
		} else {
			req.WorkingDir = defaultWorkingDir
		}
	}

	// Ensure working directory is absolute
	if !filepath.IsAbs(req.WorkingDir) {
		if abs, err := filepath.Abs(req.WorkingDir); err == nil {
			req.WorkingDir = abs
		} else {
			req.WorkingDir = defaultWorkingDir
		}
	}
}

// convertResponse converts internal response to generated response
func (s *Impl) convertResponse(response *claude.QueryResponse) generated.ClaudeQueryResponse {
	genResponse := generated.ClaudeQueryResponse{
		Result:     response.Result,
		SessionId:  response.SessionID,
		DurationMs: response.DurationMs,
		NumTurns:   response.NumTurns,
		Type:       response.Type,
		Subtype:    response.Subtype,
		IsError:    response.IsError,
		Uuid:       response.UUID,
	}

	if response.DurationAPIMs > 0 {
		genResponse.DurationApiMs = &response.DurationAPIMs
	}

	if response.Error != "" {
		genResponse.Error = &response.Error
	}

	// Convert usage information
	s.convertUsage(response, &genResponse)

	// Convert permission denials
	s.convertPermissionDenials(response, &genResponse)

	return genResponse
}

// convertUsage converts usage information
func (s *Impl) convertUsage(response *claude.QueryResponse, genResponse *generated.ClaudeQueryResponse) {
	genResponse.Usage = generated.ClaudeQueryResponse_Usage{}

	if inputTokens, ok := response.Usage["input_tokens"].(float64); ok && inputTokens > 0 {
		inputInt := int(inputTokens)
		genResponse.Usage.InputTokens = &inputInt
	}
	if outputTokens, ok := response.Usage["output_tokens"].(float64); ok && outputTokens > 0 {
		outputInt := int(outputTokens)
		genResponse.Usage.OutputTokens = &outputInt
	}
	if cacheRead, ok := response.Usage["cache_read"].(float64); ok && cacheRead > 0 {
		cacheReadInt := int(cacheRead)
		genResponse.Usage.CacheRead = &cacheReadInt
	}
	if cacheWrite, ok := response.Usage["cache_write"].(float64); ok && cacheWrite > 0 {
		cacheWriteInt := int(cacheWrite)
		genResponse.Usage.CacheWrite = &cacheWriteInt
	}
}

// convertPermissionDenials converts permission denials
func (s *Impl) convertPermissionDenials(response *claude.QueryResponse, genResponse *generated.ClaudeQueryResponse) {
	if len(response.PermissionDenials) > 0 {
		denials := make([]generated.ClaudeQueryResponse_PermissionDenials_Item, len(response.PermissionDenials))
		for i, denial := range response.PermissionDenials {
			denials[i] = generated.ClaudeQueryResponse_PermissionDenials_Item{}
			if tool, ok := denial["tool"].(string); ok && tool != "" {
				denials[i].Tool = &tool
			}
			if reason, ok := denial["reason"].(string); ok && reason != "" {
				denials[i].Reason = &reason
			}
		}
		genResponse.PermissionDenials = &denials
	}
}

// HealthCheck implements the generated ServerInterface for health checks
func (s *Impl) HealthCheck(c *gin.Context) {
	c.JSON(200, generated.HealthResponse{
		Service: "guidara",
		Status:  generated.Ok,
	})
}

// CreateTalk implements the generated ServerInterface for talk creation
func (s *Impl) CreateTalk(c *gin.Context) {
	var request generated.CreateTalkRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid request format",
			Details: &map[string]interface{}{
				"validation_error": err.Error(),
			},
		})
		return
	}

	// Set default working directory if not provided
	workingDir := defaultWorkingDir
	if request.WorkingDir != nil && *request.WorkingDir != "" {
		workingDir = *request.WorkingDir
		// Validate that working directory is absolute
		if !filepath.IsAbs(workingDir) {
			c.JSON(400, generated.ApiError{
				Error:   "bad_request",
				Message: "Working directory must be an absolute path",
				Details: &map[string]interface{}{
					"field": "workingDir",
					"value": workingDir,
				},
			})
			return
		}
	}

	// Generate a new UUID v4 session ID
	sessionID := generateUUID()
	now := time.Now()

	// Create session data for storage
	newSession := &talk.Session{
		ID:                  sessionID,
		WorkingDir:          workingDir,
		ConversationHistory: []talk.ConversationTurn{},
		CreatedAt:           now,
		LastActivity:        now,
		TotalTurns:          0,
	}

	// Set title from project name if provided
	if request.ProjectName != nil && *request.ProjectName != "" {
		newSession.Title = request.ProjectName
	}

	// Save session to storage
	if err := s.sessionStorage.SaveSession(newSession); err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: "Failed to save session",
			Details: &map[string]interface{}{
				"error": err.Error(),
			},
		})
		return
	}

	// Create session response
	allowDangerous := false // デフォルトは危険な操作を許可しない
	response := generated.TalkResponse{
		Id:             sessionID,
		WorkingDir:     workingDir,
		CreatedAt:      now,
		LastActivity:   &now,
		TotalTurns:     0,
		AllowDangerous: &allowDangerous,
	}

	if request.ProjectName != nil {
		response.ProjectName = request.ProjectName
	}

	c.JSON(201, response)
}

// UpdateTalkTitle implements the generated ServerInterface for talk title updates
func (s *Impl) UpdateTalkTitle(c *gin.Context, talkID string) {
	// Validate session ID format
	if !s.claudeAPI.ValidateSessionID(talkID) {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid session ID format",
			Details: &map[string]interface{}{
				"field":    "talkID",
				"value":    talkID,
				"expected": "UUID v4 format",
			},
		})
		return
	}

	var request generated.UpdateTalkTitleRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid request format",
			Details: &map[string]interface{}{
				"validation_error": err.Error(),
			},
		})
		return
	}

	// Validate title
	if request.Title == "" {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Title cannot be empty",
			Details: &map[string]interface{}{
				"field": "title",
			},
		})
		return
	}

	if len(request.Title) > 255 {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Title cannot exceed 255 characters",
			Details: &map[string]interface{}{
				"field":         "title",
				"max_length":    255,
				"actual_length": len(request.Title),
			},
		})
		return
	}

	// Update session title in storage
	if err := s.sessionStorage.UpdateSessionTitle(talkID, &request.Title); err != nil {
		if strings.Contains(err.Error(), "セッションが見つかりません") {
			c.JSON(404, generated.ApiError{
				Error:   "not_found",
				Message: "Session not found",
				Details: &map[string]interface{}{
					"talkID": talkID,
				},
			})
		} else {
			c.JSON(500, generated.ApiError{
				Error:   "internal_server_error",
				Message: "Failed to update session title",
				Details: &map[string]interface{}{
					"error": err.Error(),
				},
			})
		}
		return
	}

	// Load the updated session to return current data
	updatedSession, err := s.sessionStorage.LoadSession(talkID)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: "Failed to load updated session",
			Details: &map[string]interface{}{
				"error": err.Error(),
			},
		})
		return
	}

	// Create response
	response := generated.TalkResponse{
		Id:             updatedSession.ID,
		WorkingDir:     updatedSession.WorkingDir,
		CreatedAt:      updatedSession.CreatedAt,
		LastActivity:   &updatedSession.LastActivity,
		TotalTurns:     updatedSession.TotalTurns,
		AllowDangerous: &updatedSession.AllowDangerous,
	}

	if updatedSession.Title != nil {
		response.ProjectName = updatedSession.Title
	}

	c.JSON(200, response)
}

// UpdateTalkAllowDangerous トークの危険な操作許可フラグを更新する
func (s *Impl) UpdateTalkAllowDangerous(c *gin.Context, talkID string) {
	// Request body parsing
	var request generated.UpdateTalkAllowDangerousRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
		return
	}

	// Update session allow dangerous flag
	err := s.sessionStorage.UpdateSessionAllowDangerous(talkID, request.AllowDangerous)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: "Failed to update session allow dangerous flag",
		})
		return
	}

	// Get updated session
	updatedSession, err := s.sessionStorage.LoadSession(talkID)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: "Failed to load updated session",
		})
		return
	}

	// Create response
	response := generated.TalkResponse{
		Id:             updatedSession.ID,
		WorkingDir:     updatedSession.WorkingDir,
		CreatedAt:      updatedSession.CreatedAt,
		LastActivity:   &updatedSession.LastActivity,
		TotalTurns:     updatedSession.TotalTurns,
		AllowDangerous: &updatedSession.AllowDangerous,
	}

	if updatedSession.Title != nil {
		response.ProjectName = updatedSession.Title
	}

	c.JSON(200, response)
}

// ListTalks implements the generated ServerInterface for talk listing
func (s *Impl) ListTalks(c *gin.Context) {
	// Get all session metadata from storage
	sessionMetadata, err := s.sessionStorage.ListSessions()
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: "Failed to retrieve sessions",
			Details: &map[string]interface{}{
				"error": err.Error(),
			},
		})
		return
	}

	// Convert to generated types
	talks := make([]generated.TalkMetadata, len(sessionMetadata))
	for i, meta := range sessionMetadata {
		talks[i] = generated.TalkMetadata{
			Id:                  meta.ID,
			ClaudeCodeSessionId: meta.ClaudeCodeSessionID,
			Title:               meta.Title,
			WorkingDir:          meta.WorkingDir,
			CreatedAt:           meta.CreatedAt,
			LastActivity:        meta.LastActivity,
			TotalTurns:          meta.TotalTurns,
			FileSize:            int(meta.FileSize),
		}
	}

	response := generated.TalkListResponse{
		Talks: &talks,
	}

	c.JSON(200, response)
}

// GetTalk implements the generated ServerInterface for talk retrieval
func (s *Impl) GetTalk(c *gin.Context, talkID string) {
	// Validate session ID format
	if !s.claudeAPI.ValidateSessionID(talkID) {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid session ID format",
			Details: &map[string]interface{}{
				"field":    "talkID",
				"value":    talkID,
				"expected": "UUID v4 format",
			},
		})
		return
	}

	// Load session from storage
	sessionData, err := s.sessionStorage.LoadSession(talkID)
	if err != nil {
		if strings.Contains(err.Error(), "セッションが見つかりません") {
			c.JSON(404, generated.ApiError{
				Error:   "not_found",
				Message: "Session not found",
				Details: &map[string]interface{}{
					"talkID": talkID,
				},
			})
		} else {
			c.JSON(500, generated.ApiError{
				Error:   "internal_server_error",
				Message: "Failed to load session",
				Details: &map[string]interface{}{
					"error": err.Error(),
				},
			})
		}
		return
	}

	// Convert conversation history to generated types
	conversationHistory := make([]generated.ConversationTurn, len(sessionData.ConversationHistory))
	for i, turn := range sessionData.ConversationHistory {
		conversationHistory[i] = generated.ConversationTurn{
			Id:         turn.ID,
			Prompt:     turn.Prompt,
			Response:   turn.Response,
			Timestamp:  turn.Timestamp,
			DurationMs: turn.DurationMs,
			Usage:      turn.Usage,
			Error:      turn.Error,
		}
	}

	// Create response
	response := generated.TalkDetailResponse{
		Id:                  sessionData.ID,
		Title:               sessionData.Title,
		WorkingDir:          sessionData.WorkingDir,
		CreatedAt:           sessionData.CreatedAt,
		LastActivity:        sessionData.LastActivity,
		TotalTurns:          sessionData.TotalTurns,
		AllowDangerous:      &sessionData.AllowDangerous,
		ConversationHistory: conversationHistory,
	}

	c.JSON(200, response)
}

// DeleteTalk implements the generated ServerInterface for talk deletion
func (s *Impl) DeleteTalk(c *gin.Context, talkID string) {
	// Validate session ID format
	if !s.claudeAPI.ValidateSessionID(talkID) {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid session ID format",
			Details: &map[string]interface{}{
				"field":    "talkID",
				"value":    talkID,
				"expected": "UUID v4 format",
			},
		})
		return
	}

	// Delete session from storage
	if err := s.sessionStorage.DeleteSession(talkID); err != nil {
		if strings.Contains(err.Error(), "削除対象のセッションが見つかりません") {
			c.JSON(404, generated.ApiError{
				Error:   "not_found",
				Message: "Session not found",
				Details: &map[string]interface{}{
					"talkID": talkID,
				},
			})
		} else {
			c.JSON(500, generated.ApiError{
				Error:   "internal_server_error",
				Message: "Failed to delete session",
				Details: &map[string]interface{}{
					"error": err.Error(),
				},
			})
		}
		return
	}

	// Return 204 No Content for successful deletion
	c.Status(204)
}

// handleDirectoryList handles GET /api/directories
func (s *Server) handleDirectoryList(c *gin.Context) {
	// Get and expand base directory from config
	baseDir := strings.TrimSpace(s.cfg.BaseDirectory)
	expandedBaseDir, err := expandHomePath(baseDir)
	if err != nil {
		c.JSON(400, DirectoryListResponse{
			BaseDirectory: baseDir,
			CurrentPath:   "",
			Directories:   []DirectoryEntry{},
			Error:         &[]string{fmt.Sprintf("Failed to expand base directory: %v", err)}[0],
		})
		return
	}

	// Get optional path parameter to list subdirectories
	path := c.Query("path")
	var currentPath string

	if path == "" {
		// Start from base directory
		currentPath = expandedBaseDir
	} else {
		// Expand home directory if provided in path parameter
		expandedPath, err := expandHomePath(path)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to expand home path: %v", err)
			c.JSON(400, DirectoryListResponse{
				BaseDirectory: expandedBaseDir,
				CurrentPath:   path,
				Directories:   []DirectoryEntry{},
				Error:         &errMsg,
			})
			return
		}

		// Validate that path is within the base directory
		if !strings.HasPrefix(expandedPath, expandedBaseDir) {
			errMsg := "Path not within allowed base directory"
			c.JSON(400, DirectoryListResponse{
				BaseDirectory: expandedBaseDir,
				CurrentPath:   path,
				Directories:   []DirectoryEntry{},
				Error:         &errMsg,
			})
			return
		}
		currentPath = expandedPath
	}

	// List directories in the current path
	var directories []DirectoryEntry
	entries, err := os.ReadDir(currentPath)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to read directory: %v", err)
		c.JSON(400, DirectoryListResponse{
			BaseDirectory: expandedBaseDir,
			CurrentPath:   currentPath,
			Directories:   []DirectoryEntry{},
			Error:         &errMsg,
		})
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue // Skip entries we can't get info for
			}
			directories = append(directories, DirectoryEntry{
				Name:     entry.Name(),
				Path:     filepath.Join(currentPath, entry.Name()),
				IsDir:    true,
				Modified: info.ModTime().Format(time.RFC3339),
			})
		}
	}

	// Sort directories by name
	sort.Slice(directories, func(i, j int) bool {
		return directories[i].Name < directories[j].Name
	})

	response := DirectoryListResponse{
		BaseDirectory: expandedBaseDir,
		CurrentPath:   currentPath,
		Directories:   directories,
		Error:         nil,
	}

	c.JSON(200, response)
}

// expandHomePath expands ~ to the user's home directory
func expandHomePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		usr, err := user.Current()
		if err != nil {
			return path, err
		}

		if path == "~" {
			return usr.HomeDir, nil
		}

		return filepath.Join(usr.HomeDir, path[2:]), nil
	}

	return path, nil
}

// generateUUID creates a UUID v4 string
func generateUUID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		// Fallback to timestamp-based ID if crypto/rand fails
		return fmt.Sprintf("session-%d", time.Now().UnixNano())
	}

	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// responseWriter wraps gin.ResponseWriter to capture response body
type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// customLoggerMiddleware creates a custom logging middleware using slog
func customLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Read request body
		requestBody := ""
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				// Restore the body for further processing
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Wrap the response writer to capture response body
		responseBody := &bytes.Buffer{}
		wrappedWriter := &responseWriter{
			ResponseWriter: c.Writer,
			body:           responseBody,
		}
		c.Writer = wrappedWriter

		// Capture request headers (excluding sensitive ones)
		requestHeaders := make(map[string]string)
		for name, values := range c.Request.Header {
			// Skip sensitive headers
			if strings.ToLower(name) != "authorization" && strings.ToLower(name) != "cookie" {
				if len(values) > 0 {
					requestHeaders[name] = values[0]
				}
			}
		}

		// Capture query parameters
		queryParams := make(map[string]string)
		for key, values := range c.Request.URL.Query() {
			if len(values) > 0 {
				queryParams[key] = values[0]
			}
		}

		// Build request log
		requestLog := logger.APIRequestLog{
			Method:      c.Request.Method,
			Path:        path,
			ClientIP:    c.ClientIP(),
			UserAgent:   c.GetHeader("User-Agent"),
			Headers:     requestHeaders,
			QueryParams: queryParams,
			RequestBody: requestBody,
			RequestSize: len(requestBody),
			Timestamp:   start.Format(time.RFC3339),
		}

		// Log detailed request for API endpoints (not for static files)
		if strings.HasPrefix(path, "/api/") {
			logger.LogDetailedAPIRequest(requestLog)
		}

		// Process request
		c.Next()

		// Calculate request duration
		duration := time.Since(start)

		// Build full path with query params
		if raw != "" {
			path = path + "?" + raw
		}

		// Capture response headers
		responseHeaders := make(map[string]string)
		for name, values := range c.Writer.Header() {
			if len(values) > 0 {
				responseHeaders[name] = values[0]
			}
		}

		// Build response log
		responseLog := logger.APIResponseLog{
			StatusCode:   c.Writer.Status(),
			Headers:      responseHeaders,
			ResponseBody: responseBody.String(),
			ResponseSize: responseBody.Len(),
			Duration:     duration.Milliseconds(),
			CacheHit:     c.Writer.Header().Get("X-Cache") == "HIT",
		}

		// Log detailed response for API endpoints
		if strings.HasPrefix(requestLog.Path, "/api/") {
			logger.LogDetailedAPIResponse(requestLog.Method, requestLog.Path, responseLog)
			logger.LogAPIComplete(requestLog, responseLog)
		} else {
			// Log basic request for static files
			logger.LogAPIRequest(
				c.Request.Method,
				path,
				c.ClientIP(),
				c.Writer.Status(),
				duration,
			)
		}
	}
}

// CORSMiddleware configures CORS headers for development
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// 開発環境用にlocalhost:3000からのリクエストを許可
		if origin == "http://localhost:3000" || origin == "http://127.0.0.1:3000" {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Accept, Origin")
		c.Header("Access-Control-Max-Age", "3600")

		// OPTIONSリクエストに対するレスポンス
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
