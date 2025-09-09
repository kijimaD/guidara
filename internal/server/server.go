// Package server provides HTTP server functionality for Guidara
package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"guidara/internal/config"
	"guidara/internal/generated"
	"guidara/internal/session"
	"guidara/internal/websocket"
)

// Server represents the HTTP server
type Server struct {
	cfg            *config.Config
	Router         *gin.Engine
	sessionManager session.Manager
	websocketHub   *websocket.Hub
}

// NewGin creates a new Gin server with the provided configuration
func NewGin(cfg *config.Config, sessionManager session.Manager) *Server {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Create WebSocket hub
	hub := websocket.NewHub(sessionManager)
	go hub.Run()

	server := &Server{
		cfg:            cfg,
		Router:         router,
		sessionManager: sessionManager,
		websocketHub:   hub,
	}

	// Register API handlers
	generated.RegisterHandlers(router, server)

	// Register WebSocket endpoint
	router.GET("/ws", gin.WrapH(http.HandlerFunc(hub.HandleWebSocket)))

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

// GetSessions returns all active sessions
func (s *Server) GetSessions(c *gin.Context) {
	sessions, err := s.sessionManager.ListSessions()
	if err != nil {
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.JSON(200, sessions)
}

// CreateSession creates a new session
func (s *Server) CreateSession(c *gin.Context) {
	var req session.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": err.Error()})
		return
	}

	sess, err := s.sessionManager.CreateSession(req)
	if err != nil {
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.JSON(201, sess)
}

// DeleteSession removes a session
func (s *Server) DeleteSession(c *gin.Context, sessionID string) {
	if err := s.sessionManager.DeleteSession(sessionID); err != nil {
		if err.Error() == fmt.Sprintf("session not found: %s", sessionID) {
			c.JSON(404, gin.H{"error": "not_found", "message": err.Error()})
			return
		}
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.Status(204)
}

// GetSession returns details of a specific session
func (s *Server) GetSession(c *gin.Context, sessionID string) {
	sess, err := s.sessionManager.GetSession(sessionID)
	if err != nil {
		if err.Error() == fmt.Sprintf("session not found: %s", sessionID) {
			c.JSON(404, gin.H{"error": "not_found", "message": err.Error()})
			return
		}
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.JSON(200, sess)
}

// SendInput sends input to a session
func (s *Server) SendInput(c *gin.Context, sessionID string) {
	var req session.InputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": err.Error()})
		return
	}

	if err := s.sessionManager.SendInput(sessionID, req.Data); err != nil {
		if err.Error() == fmt.Sprintf("session not found: %s", sessionID) {
			c.JSON(404, gin.H{"error": "not_found", "message": err.Error()})
			return
		}
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.Status(200)
}

// ResizeTerminal resizes a session's terminal
func (s *Server) ResizeTerminal(c *gin.Context, sessionID string) {
	var req session.ResizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "bad_request", "message": err.Error()})
		return
	}

	if err := s.sessionManager.ResizeTerminal(sessionID, req.Cols, req.Rows); err != nil {
		if err.Error() == fmt.Sprintf("session not found: %s", sessionID) {
			c.JSON(404, gin.H{"error": "not_found", "message": err.Error()})
			return
		}
		c.JSON(500, gin.H{"error": "internal_server_error", "message": err.Error()})
		return
	}

	c.Status(200)
}
