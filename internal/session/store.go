package session

import (
	"fmt"
	"sync"
)

// Store interface defines methods for session persistence
type Store interface {
	Save(session *Session) error
	Load(id string) (*Session, error)
	LoadAll() ([]*Session, error)
	Delete(id string) error
	UpdateLastActivity(id string) error
}

// MemoryStore implements Store using in-memory storage
type MemoryStore struct {
	sessions map[string]*Session
	mutex    sync.RWMutex
}

// NewMemoryStore creates a new memory-based session store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		sessions: make(map[string]*Session),
	}
}

// Save stores a session in memory
func (ms *MemoryStore) Save(session *Session) error {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	// Create a copy of the session to avoid reference issues
	sessionCopy := &Session{
		ID:           session.ID,
		DisplayName:  session.DisplayName,
		WorkingDir:   session.WorkingDir,
		Status:       session.Status,
		CreatedAt:    session.CreatedAt,
		LastActivity: session.LastActivity,
		Process:      session.Process,
		Subscribers:  session.Subscribers,
	}

	ms.sessions[session.ID] = sessionCopy
	return nil
}

// Load retrieves a session from memory
func (ms *MemoryStore) Load(id string) (*Session, error) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	session, exists := ms.sessions[id]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", id)
	}

	return session, nil
}

// LoadAll retrieves all sessions from memory
func (ms *MemoryStore) LoadAll() ([]*Session, error) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	sessions := make([]*Session, 0, len(ms.sessions))
	for _, session := range ms.sessions {
		sessions = append(sessions, session)
	}

	return sessions, nil
}

// Delete removes a session from memory
func (ms *MemoryStore) Delete(id string) error {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	if _, exists := ms.sessions[id]; !exists {
		return fmt.Errorf("session not found: %s", id)
	}

	delete(ms.sessions, id)
	return nil
}

// UpdateLastActivity updates the last activity timestamp for a session
func (ms *MemoryStore) UpdateLastActivity(id string) error {
	session, err := ms.Load(id)
	if err != nil {
		return err
	}

	session.UpdateLastActivity()
	return ms.Save(session)
}
