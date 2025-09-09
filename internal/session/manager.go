package session

import (
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"guidara/internal/config"
	"guidara/internal/process"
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

// ProcessManager is an alias for process.Manager
type ProcessManager = process.Manager

// Process is an alias for process.Interface
type Process = process.Interface

// DefaultManager implements Manager
type DefaultManager struct {
	sessions       map[string]*Session
	store          Store
	processManager ProcessManager
	config         *config.Config
	mutex          sync.RWMutex
}

// NewManager creates a new session manager
func NewManager(store Store, processManager ProcessManager, cfg *config.Config) *DefaultManager {
	manager := &DefaultManager{
		sessions:       make(map[string]*Session),
		store:          store,
		processManager: processManager,
		config:         cfg,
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

	// Start Claude Code process
	if m.processManager != nil {
		claudeProcess, err := m.processManager.Start(
			req.WorkingDir,
			m.config.ClaudeCodeCommand,
			m.config.ClaudeCodePath,
		)
		if err != nil {
			delete(m.sessions, sessionID)
			_ = m.store.Delete(sessionID) // Ignore delete errors when process start fails
			return nil, fmt.Errorf("failed to start Claude Code process: %w", err)
		}
		session.Process = claudeProcess

		// Monitor process for status changes
		go m.monitorProcess(session)
	} else {
		// Fallback for when no process manager is provided
		session.Process = nil
	}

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

	// Terminate Claude Code process
	if m.processManager != nil && session.Process != nil {
		_ = m.processManager.Stop(session.Process) // Ignore stop errors during deletion
	}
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
func (m *DefaultManager) SendInput(id string, data string) error {
	session, err := m.GetSession(id)
	if err != nil {
		return err
	}

	if session.GetStatus() == StatusTerminated {
		return fmt.Errorf("cannot send input to terminated session: %s", id)
	}

	// Send input to Claude Code process
	if m.processManager != nil && session.Process != nil {
		err := m.processManager.SendInput(session.Process, data)
		if err != nil {
			return fmt.Errorf("failed to send input to process: %w", err)
		}
	} else {
		// Fallback simulation when no process manager
		session.UpdateStatus(StatusAIRunning)
		go func() {
			time.Sleep(1 * time.Second)
			session.UpdateStatus(StatusIdle)
		}()
	}

	session.UpdateLastActivity()

	// Persist activity update
	if err := m.store.Save(session); err != nil {
		return fmt.Errorf("failed to update session activity: %w", err)
	}

	return nil
}

// ResizeTerminal resizes the terminal for a session
func (m *DefaultManager) ResizeTerminal(id string, cols, rows int) error {
	session, err := m.GetSession(id)
	if err != nil {
		return err
	}

	if session.GetStatus() == StatusTerminated {
		return fmt.Errorf("cannot resize terminal for terminated session: %s", id)
	}

	// Resize PTY
	if m.processManager != nil && session.Process != nil {
		err := m.processManager.ResizeTerminal(session.Process, cols, rows)
		if err != nil {
			return fmt.Errorf("failed to resize terminal: %w", err)
		}
	}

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
			// Terminate Claude Code process
			if m.processManager != nil && session.Process != nil {
				_ = m.processManager.Stop(session.Process) // Ignore stop errors during shutdown
			}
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

// monitorProcess monitors a Claude Code process and updates session status
func (m *DefaultManager) monitorProcess(session *Session) {
	if session.Process == nil {
		return
	}

	statusChan := session.Process.GetStatusChan()
	outputChan := session.Process.GetOutputChan()
	errorChan := session.Process.GetErrorChan()

	for {
		select {
		case processStatus := <-statusChan:
			// Convert process.Status to session.Status
			var sessionStatus Status
			switch string(processStatus) {
			case "starting":
				sessionStatus = StatusStarting
			case "idle":
				sessionStatus = StatusIdle
			case "ai_running":
				sessionStatus = StatusAIRunning
			case "waiting_input":
				sessionStatus = StatusWaitingInput
			case "error":
				sessionStatus = StatusError
			case "terminated":
				sessionStatus = StatusTerminated
			default:
				sessionStatus = StatusIdle
			}

			// Update session status
			session.UpdateStatus(sessionStatus)
			session.UpdateLastActivity()

			// Persist status change
			if err := m.store.Save(session); err != nil {
				// Log error but continue monitoring
				continue
			}

		case output := <-outputChan:
			// Broadcast output to subscribers
			event := Event{
				Type:      "output",
				SessionID: session.ID,
				Data:      output,
				Timestamp: time.Now(),
			}
			session.BroadcastEvent(event)

		case err := <-errorChan:
			// Broadcast error to subscribers
			event := Event{
				Type:      "error",
				SessionID: session.ID,
				Data:      err.Error(),
				Timestamp: time.Now(),
			}
			session.BroadcastEvent(event)

		case <-time.After(30 * time.Second):
			// Check if process is still alive
			if session.GetStatus() == StatusTerminated {
				return
			}
		}
	}
}
