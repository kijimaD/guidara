package session

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Manager interface defines methods for managing Claude Code sessions
type Manager interface {
	CreateSession(req CreateSessionRequest) (*Session, error)
	GetSession(id string) (*Session, error)
	ListSessions() ([]*Session, error)
	DeleteSession(id string) error
	SendInput(id string, data string) error
	ResizeTerminal(id string, cols, rows int) error
	Subscribe(sessionID, subscriberID string) (<-chan Event, error)
	Unsubscribe(sessionID, subscriberID string) error
	Shutdown() error
}

// DefaultManager implements Manager
type DefaultManager struct {
	sessions map[string]*Session
	store    Store
	mutex    sync.RWMutex
}

// NewManager creates a new session manager
func NewManager(store Store) *DefaultManager {
	manager := &DefaultManager{
		sessions: make(map[string]*Session),
		store:    store,
	}

	// Load existing sessions from store
	if sessions, err := store.LoadAll(); err == nil {
		for _, session := range sessions {
			// Reset status for loaded sessions (they're not actually running)
			session.Status = StatusTerminated
			manager.sessions[session.ID] = session
		}
	}

	return manager
}

// CreateSession creates a new Claude Code session
func (m *DefaultManager) CreateSession(req CreateSessionRequest) (*Session, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Validate working directory
	if !filepath.IsAbs(req.WorkingDir) {
		return nil, fmt.Errorf("working directory must be absolute path: %s", req.WorkingDir)
	}

	// Generate unique session ID
	sessionID := uuid.New().String()

	// Create session
	session := &Session{
		ID:           sessionID,
		DisplayName:  req.DisplayName,
		WorkingDir:   req.WorkingDir,
		Status:       StatusStarting,
		CreatedAt:    time.Now(),
		LastActivity: time.Now(),
		Subscribers:  make(map[string]chan Event),
	}

	// Store session
	m.sessions[sessionID] = session

	// Persist to storage
	if err := m.store.Save(session); err != nil {
		delete(m.sessions, sessionID)
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	// TODO: Start Claude Code process
	// For now, just set status to idle
	session.UpdateStatus(StatusIdle)

	return session, nil
}

// GetSession retrieves a session by ID
func (m *DefaultManager) GetSession(id string) (*Session, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	session, exists := m.sessions[id]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", id)
	}

	return session, nil
}

// ListSessions returns all active sessions
func (m *DefaultManager) ListSessions() ([]*Session, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	sessions := make([]*Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// DeleteSession removes a session and terminates its process
func (m *DefaultManager) DeleteSession(id string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	session, exists := m.sessions[id]
	if !exists {
		return fmt.Errorf("session not found: %s", id)
	}

	// TODO: Terminate Claude Code process

	// Update status
	session.UpdateStatus(StatusTerminated)

	// Close all subscriber channels
	for subscriberID := range session.Subscribers {
		session.Unsubscribe(subscriberID)
	}

	// Remove from memory
	delete(m.sessions, id)

	// Remove from storage
	if err := m.store.Delete(id); err != nil {
		return fmt.Errorf("failed to delete session from store: %w", err)
	}

	return nil
}

// SendInput sends input data to a session
func (m *DefaultManager) SendInput(id string, _ string) error {
	session, err := m.GetSession(id)
	if err != nil {
		return err
	}

	if session.GetStatus() == StatusTerminated {
		return fmt.Errorf("cannot send input to terminated session: %s", id)
	}

	// TODO: Send input to Claude Code process

	// Update last activity
	session.UpdateLastActivity()
	session.UpdateStatus(StatusAIRunning)

	// Persist activity update
	if err := m.store.Save(session); err != nil {
		return fmt.Errorf("failed to update session activity: %w", err)
	}

	return nil
}

// ResizeTerminal resizes the terminal for a session
func (m *DefaultManager) ResizeTerminal(id string, _, _ int) error {
	session, err := m.GetSession(id)
	if err != nil {
		return err
	}

	if session.GetStatus() == StatusTerminated {
		return fmt.Errorf("cannot resize terminal for terminated session: %s", id)
	}

	// TODO: Resize PTY

	// Update last activity
	session.UpdateLastActivity()

	return nil
}

// Subscribe subscribes to events from a specific session
func (m *DefaultManager) Subscribe(sessionID, subscriberID string) (<-chan Event, error) {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	return session.Subscribe(subscriberID), nil
}

// Unsubscribe removes subscription to session events
func (m *DefaultManager) Unsubscribe(sessionID, subscriberID string) error {
	session, err := m.GetSession(sessionID)
	if err != nil {
		return err
	}

	session.Unsubscribe(subscriberID)
	return nil
}

// Shutdown gracefully shuts down the session manager
func (m *DefaultManager) Shutdown() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Terminate all active sessions
	for id, session := range m.sessions {
		if session.GetStatus() != StatusTerminated {
			// TODO: Terminate Claude Code process
			session.UpdateStatus(StatusTerminated)

			// Close all subscriber channels
			for subscriberID := range session.Subscribers {
				session.Unsubscribe(subscriberID)
			}
		}

		// Save final state
		if err := m.store.Save(session); err != nil {
			// Log error but continue shutdown
			continue
		}

		delete(m.sessions, id)
	}

	return nil
}
