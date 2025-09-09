package session

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"guidara/internal/config"
)

func TestSessionManager_CreateSession(t *testing.T) {
	// Setup memory storage
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Create session
	req := CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}

	session, err := manager.CreateSession(req)
	require.NoError(t, err)

	// Verify session properties
	assert.NotEmpty(t, session.ID)
	assert.Equal(t, "Test Session", session.DisplayName)
	assert.Equal(t, "/tmp/test", session.WorkingDir)
	assert.Equal(t, StatusIdle, session.Status)
	assert.False(t, session.CreatedAt.IsZero())
	assert.False(t, session.LastActivity.IsZero())
}

func TestSessionManager_GetSession(t *testing.T) {
	// Setup
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Create session
	req := CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}

	created, err := manager.CreateSession(req)
	require.NoError(t, err)

	// Get session
	retrieved, err := manager.GetSession(created.ID)
	require.NoError(t, err)

	assert.Equal(t, created.ID, retrieved.ID)
	assert.Equal(t, created.DisplayName, retrieved.DisplayName)
	assert.Equal(t, created.WorkingDir, retrieved.WorkingDir)
}

func TestSessionManager_ListSessions(t *testing.T) {
	// Setup
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Initially empty
	sessions, err := manager.ListSessions()
	require.NoError(t, err)
	assert.Empty(t, sessions)

	// Create multiple sessions
	req1 := CreateSessionRequest{DisplayName: "Session 1", WorkingDir: "/tmp/test1"}
	req2 := CreateSessionRequest{DisplayName: "Session 2", WorkingDir: "/tmp/test2"}

	_, err = manager.CreateSession(req1)
	require.NoError(t, err)

	_, err = manager.CreateSession(req2)
	require.NoError(t, err)

	// List sessions
	sessions, err = manager.ListSessions()
	require.NoError(t, err)
	assert.Len(t, sessions, 2)
}

func TestSessionManager_DeleteSession(t *testing.T) {
	// Setup
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Create session
	req := CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}

	session, err := manager.CreateSession(req)
	require.NoError(t, err)

	// Delete session
	err = manager.DeleteSession(session.ID)
	require.NoError(t, err)

	// Verify session is deleted
	_, err = manager.GetSession(session.ID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "session not found")

	// Verify from storage too
	sessions, err := manager.ListSessions()
	require.NoError(t, err)
	assert.Empty(t, sessions)
}

func TestSessionManager_Subscribe(t *testing.T) {
	// Setup
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Create session
	req := CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "/tmp/test",
	}

	session, err := manager.CreateSession(req)
	require.NoError(t, err)

	// Subscribe to session events
	eventChan, err := manager.Subscribe(session.ID, "test-client")
	require.NoError(t, err)

	// Send input to trigger status change
	go func() {
		time.Sleep(100 * time.Millisecond)
		err := manager.SendInput(session.ID, "test command")
		require.NoError(t, err)
	}()

	// Wait for event
	select {
	case event := <-eventChan:
		assert.Equal(t, "status", event.Type)
		assert.Equal(t, session.ID, event.SessionID)
		assert.Equal(t, StatusAIRunning, event.Data)
	case <-time.After(1 * time.Second):
		t.Fatal("Timeout waiting for event")
	}

	// Unsubscribe
	err = manager.Unsubscribe(session.ID, "test-client")
	assert.NoError(t, err)
}

func TestSessionManager_InvalidWorkingDir(t *testing.T) {
	// Setup
	store := NewMemoryStore()
	cfg := &config.Config{ClaudeCodeCommand: "claude-code", ClaudeCodePath: ""}
	manager := NewManager(store, nil, cfg)

	// Try to create session with relative path
	req := CreateSessionRequest{
		DisplayName: "Test Session",
		WorkingDir:  "relative/path", // Invalid - must be absolute
	}

	_, err := manager.CreateSession(req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "working directory must be absolute path")
}
