// Package session provides session management for Claude Code processes
package session

import (
	"sync"
	"time"
)

// Status represents the current state of a Claude Code session
type Status string

const (
	// StatusStarting indicates the session is initializing
	StatusStarting Status = "starting"
	// StatusIdle indicates the session is idle and ready for input
	StatusIdle Status = "idle"
	// StatusAIRunning indicates the AI is processing
	StatusAIRunning Status = "ai_running"
	// StatusWaitingInput indicates the session is waiting for user input
	StatusWaitingInput Status = "waiting_input"
	// StatusError indicates the session has encountered an error
	StatusError Status = "error"
	// StatusTerminated indicates the session has been terminated
	StatusTerminated Status = "terminated"
)

// Session represents a Claude Code session
type Session struct {
	ID           string                `json:"id"`
	DisplayName  string                `json:"displayName"`
	WorkingDir   string                `json:"workingDir"`
	Status       Status                `json:"status"`
	CreatedAt    time.Time             `json:"createdAt"`
	LastActivity time.Time             `json:"lastActivityAt"`
	Process      Process               `json:"-"`
	Subscribers  map[string]chan Event `json:"-"`
	mutex        sync.RWMutex          `json:"-"`
}

// Event represents an event from a session
type Event struct {
	Type      string      `json:"type"`
	SessionID string      `json:"sessionId"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// ClaudeProcess represents a running Claude Code process
type ClaudeProcess struct {
	ID         string
	PID        int
	PTYPath    string
	Status     Status
	OutputChan chan string
	StatusChan chan Status
	ErrorChan  chan error
}

// CreateSessionRequest represents a request to create a new session
type CreateSessionRequest struct {
	DisplayName string `json:"displayName" binding:"required"`
	WorkingDir  string `json:"workingDir" binding:"required"`
}

// InputRequest represents input data to be sent to a session
type InputRequest struct {
	Data string `json:"data" binding:"required"`
}

// ResizeRequest represents a terminal resize request
type ResizeRequest struct {
	Cols int `json:"cols" binding:"required,min=1"`
	Rows int `json:"rows" binding:"required,min=1"`
}

// UpdateStatus safely updates the session status
func (s *Session) UpdateStatus(status Status) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.Status = status
	s.LastActivity = time.Now()

	// Notify all subscribers
	event := Event{
		Type:      "status",
		SessionID: s.ID,
		Data:      status,
		Timestamp: time.Now(),
	}

	for _, ch := range s.Subscribers {
		select {
		case ch <- event:
		default:
			// Non-blocking send, skip if channel is full
		}
	}
}

// GetStatus safely gets the session status
func (s *Session) GetStatus() Status {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.Status
}

// Subscribe adds a new subscriber to session events
func (s *Session) Subscribe(subscriberID string) <-chan Event {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.Subscribers == nil {
		s.Subscribers = make(map[string]chan Event)
	}

	ch := make(chan Event, 100) // Buffered channel
	s.Subscribers[subscriberID] = ch
	return ch
}

// Unsubscribe removes a subscriber from session events
func (s *Session) Unsubscribe(subscriberID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if ch, exists := s.Subscribers[subscriberID]; exists {
		close(ch)
		delete(s.Subscribers, subscriberID)
	}
}

// BroadcastEvent sends an event to all subscribers
func (s *Session) BroadcastEvent(event Event) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	for _, ch := range s.Subscribers {
		select {
		case ch <- event:
		default:
			// Non-blocking send, skip if channel is full
		}
	}
}

// UpdateLastActivity updates the last activity timestamp
func (s *Session) UpdateLastActivity() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.LastActivity = time.Now()
}
