// Package server provides HTTP server functionality for Guidara
package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"guidara/internal/config"
	"guidara/internal/generated"
)

// Server represents the HTTP server
type Server struct {
	cfg    *config.Config
	router *gin.Engine
}

// NewGin creates a new Gin server with the provided configuration
func NewGin(cfg *config.Config) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	server := &Server{
		cfg:    cfg,
		router: router,
	}

	// Register API handlers
	generated.RegisterHandlers(router, server)

	return server
}

func (s *Server) Start(_ context.Context) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	return http.ListenAndServe(addr, s.router)
}

// GetSessions returns all active sessions
func (s *Server) GetSessions(c *gin.Context) {
	c.JSON(200, []interface{}{})
}

// CreateSession creates a new session
func (s *Server) CreateSession(c *gin.Context) {
	c.JSON(201, gin.H{"message": "session created"})
}

// DeleteSession removes a session
func (s *Server) DeleteSession(c *gin.Context, sessionID string) {
	c.JSON(204, gin.H{})
}

// GetSession returns details of a specific session
func (s *Server) GetSession(c *gin.Context, sessionID string) {
	c.JSON(200, gin.H{"sessionId": sessionID})
}

// SendInput sends input to a session
func (s *Server) SendInput(c *gin.Context, sessionID string) {
	c.JSON(200, gin.H{"message": "input sent"})
}

// ResizeTerminal resizes a session's terminal
func (s *Server) ResizeTerminal(c *gin.Context, sessionID string) {
	c.JSON(200, gin.H{"message": "resized"})
}
