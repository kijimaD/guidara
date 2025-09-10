// Package server provides HTTP server functionality for Guidara
package server

import (
	"context"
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

// Server represents the HTTP server
type Server struct {
	cfg       *config.Config
	Router    *gin.Engine
	claudeAPI claude.APIExecutorInterface
}

// ServerImpl implements the generated ServerInterface
type ServerImpl struct {
	cfg       *config.Config
	claudeAPI claude.APIExecutorInterface
}

// NewServerImpl creates a new server implementation
func NewServerImpl(cfg *config.Config) *ServerImpl {
	return &ServerImpl{
		cfg:       cfg,
		claudeAPI: claude.NewAPIExecutor(cfg),
	}
}

// NewGin creates a new Gin server with the provided configuration
func NewGin(cfg *config.Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	server := &Server{
		cfg:       cfg,
		Router:    router,
		claudeAPI: claude.NewAPIExecutor(cfg),
	}

	// Create server implementation
	serverImpl := NewServerImpl(cfg)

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
func (s *ServerImpl) ClaudeQuery(c *gin.Context) {
	var req generated.ClaudeQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: err.Error(),
		})
		return
	}

	// Convert generated request to internal request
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
		c.JSON(400, generated.ApiError{
			Error:   "bad_request",
			Message: "invalid session ID format",
		})
		return
	}

	// Set default output format
	if claudeReq.OutputFormat == "" {
		claudeReq.OutputFormat = "json"
	}

	// Set default working directory to current directory if not provided
	if claudeReq.WorkingDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			claudeReq.WorkingDir = cwd
		} else {
			claudeReq.WorkingDir = "/tmp"
		}
	}

	// Ensure working directory is absolute
	if !filepath.IsAbs(claudeReq.WorkingDir) {
		if abs, err := filepath.Abs(claudeReq.WorkingDir); err == nil {
			claudeReq.WorkingDir = abs
		} else {
			claudeReq.WorkingDir = "/tmp"
		}
	}

	// Execute Claude Code query with timeout
	timeout := 2 * time.Minute
	response, err := s.claudeAPI.ExecuteWithTimeout(claudeReq, timeout)
	if err != nil {
		c.JSON(500, generated.ApiError{
			Error:   "internal_server_error",
			Message: err.Error(),
		})
		return
	}

	// Convert internal response to generated response
	genResponse := generated.ClaudeQueryResponse{
		Result:        response.Result,
		SessionId:     response.SessionID,
		DurationMs:    response.DurationMs,
		NumTurns:      response.NumTurns,
		TotalCostUsd:  response.TotalCostUsd,
		Type:          response.Type,
		Subtype:       response.Subtype,
		IsError:       response.IsError,
		Uuid:          response.UUID,
	}

	if response.DurationApiMs > 0 {
		genResponse.DurationApiMs = &response.DurationApiMs
	}

	if response.Error != "" {
		genResponse.Error = &response.Error
	}

	// Convert usage information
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

	// Convert permission denials if any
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

	// Return the Claude Code response
	if genResponse.IsError {
		c.JSON(400, genResponse)
		return
	}

	c.JSON(200, genResponse)
}

// HealthCheck implements the generated ServerInterface for health checks
func (s *ServerImpl) HealthCheck(c *gin.Context) {
	c.JSON(200, generated.HealthResponse{
		Service: "guidara",
		Status:  generated.Ok,
	})
}
