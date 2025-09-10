// Package server provides HTTP server functionality for Guidara
package server

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"guidara/internal/claude"
	"guidara/internal/config"
	"guidara/internal/generated"
)

const (
	// defaultWorkingDir is the fallback working directory
	defaultWorkingDir = "/tmp"
)

// Server represents the HTTP server
type Server struct {
	cfg       *config.Config
	Router    *gin.Engine
	claudeAPI claude.APIExecutorInterface
}

// Impl implements the generated ServerInterface
type Impl struct {
	cfg       *config.Config
	claudeAPI claude.APIExecutorInterface
}

// NewServerImpl creates a new server implementation
func NewServerImpl(cfg *config.Config) *Impl {
	return &Impl{
		cfg:       cfg,
		claudeAPI: claude.NewAPIExecutor(cfg),
	}
}

// NewServerImplWithAPI creates a server implementation with a custom API executor (for testing)
func NewServerImplWithAPI(cfg *config.Config, api claude.APIExecutorInterface) *Impl {
	return &Impl{
		cfg:       cfg,
		claudeAPI: api,
	}
}

// NewGin creates a new Gin server with the provided configuration
func NewGin(cfg *config.Config) *Server {
	return NewGinWithAPI(cfg, claude.NewAPIExecutor(cfg))
}

// NewGinWithAPI creates a new Gin server with a custom API executor (for testing)
func NewGinWithAPI(cfg *config.Config, claudeAPI claude.APIExecutorInterface) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	server := &Server{
		cfg:       cfg,
		Router:    router,
		claudeAPI: claudeAPI,
	}

	// Create server implementation with the provided API
	serverImpl := NewServerImplWithAPI(cfg, claudeAPI)

	// Register generated handlers
	generated.RegisterHandlers(router, serverImpl)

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

// ClaudeQuery implements the generated ServerInterface for Claude API queries
func (s *Impl) ClaudeQuery(c *gin.Context) {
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

	// Execute query
	response, err := s.claudeAPI.ExecuteWithTimeout(claudeReq, 2*time.Minute)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: err.Error(),
		})
		return
	}

	// Convert response
	genResponse := s.convertResponse(response)

	// Return response
	statusCode := 200
	if genResponse.IsError {
		statusCode = 400
	}
	c.JSON(statusCode, genResponse)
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
	if req.SessionId != nil {
		claudeReq.SessionID = *req.SessionId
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

	// Validate session ID format if provided
	if !s.claudeAPI.ValidateSessionID(claudeReq.SessionID) {
		return claude.QueryRequest{}, fmt.Errorf("invalid session ID format")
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
		Result:       response.Result,
		SessionId:    response.SessionID,
		DurationMs:   response.DurationMs,
		NumTurns:     response.NumTurns,
		TotalCostUsd: response.TotalCostUsd,
		Type:         response.Type,
		Subtype:      response.Subtype,
		IsError:      response.IsError,
		Uuid:         response.UUID,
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

// CreateSession implements the generated ServerInterface for session creation
func (s *Impl) CreateSession(c *gin.Context) {
	var request generated.CreateSessionRequest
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

	// Create session response
	response := generated.SessionResponse{
		Id:           sessionID,
		WorkingDir:   workingDir,
		CreatedAt:    now,
		LastActivity: &now,
		TotalCost:    0.0,
		TotalTurns:   0,
	}

	if request.ProjectName != nil {
		response.ProjectName = request.ProjectName
	}

	c.JSON(201, response)
}

// UpdateSessionTitle implements the generated ServerInterface for session title updates
func (s *Impl) UpdateSessionTitle(c *gin.Context, sessionID string) {
	// Validate session ID format
	if !s.claudeAPI.ValidateSessionID(sessionID) {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "Invalid session ID format",
			Details: &map[string]interface{}{
				"field":    "sessionId",
				"value":    sessionID,
				"expected": "UUID v4 format",
			},
		})
		return
	}

	var request generated.UpdateSessionTitleRequest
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

	// Since this is a stateless API that doesn't maintain session persistence,
	// we return a mock session response with the updated title
	now := time.Now()
	response := generated.SessionResponse{
		Id:           sessionID,
		ProjectName:  &request.Title,      // Using ProjectName to maintain compatibility
		WorkingDir:   defaultWorkingDir,   // Default working directory since we don't persist sessions
		CreatedAt:    now.Add(-time.Hour), // Mock creation time (1 hour ago)
		LastActivity: &now,
		TotalCost:    0.0, // Default values since this is a mock response
		TotalTurns:   0,
	}

	c.JSON(200, response)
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
