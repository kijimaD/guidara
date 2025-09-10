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
)

// Server represents the HTTP server
type Server struct {
	cfg       *config.Config
	Router    *gin.Engine
	claudeAPI claude.APIExecutorInterface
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

	// Register Claude API endpoint
	router.POST("/api/claude/query", server.ClaudeQuery)

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "guidara"})
	})

	// Serve static files
	router.Static("/static", "./static")
	router.StaticFile("/", "./static/index.html")

	return server
}

// Start starts the HTTP server
func (s *Server) Start(_ context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	return http.ListenAndServe(addr, s.Router)
}

// ClaudeQuery handles Claude Code API queries
func (s *Server) ClaudeQuery(c *gin.Context) {
	var req claude.QueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": err.Error()})
		return
	}

	// Validate session ID format if provided
	if !s.claudeAPI.ValidateSessionID(req.SessionID) {
		c.JSON(400, gin.H{"error": "bad_request", "message": "invalid session ID format"})
		return
	}

	// Set default output format
	if req.OutputFormat == "" {
		req.OutputFormat = "json"
	}

	// Set default working directory to current directory if not provided
	if req.WorkingDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			req.WorkingDir = cwd
		} else {
			req.WorkingDir = "/tmp"
		}
	}

	// Ensure working directory is absolute
	if !filepath.IsAbs(req.WorkingDir) {
		if abs, err := filepath.Abs(req.WorkingDir); err == nil {
			req.WorkingDir = abs
		} else {
			req.WorkingDir = "/tmp"
		}
	}

	// Execute Claude Code query with timeout
	timeout := 2 * time.Minute
	response, err := s.claudeAPI.ExecuteWithTimeout(req, timeout)
	if err != nil {
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	// Return the Claude Code response
	if response.IsError {
		c.JSON(400, response)
		return
	}

	c.JSON(200, response)
}
