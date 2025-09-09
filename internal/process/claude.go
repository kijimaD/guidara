package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"guidara/internal/session"
)

// ClaudeProcessManager interface defines methods for managing Claude Code processes
type ClaudeProcessManager interface {
	Start(workingDir string) (*ClaudeProcess, error)
	Stop(process *ClaudeProcess) error
	SendInput(process *ClaudeProcess, data string) error
	ResizeTerminal(process *ClaudeProcess, cols, rows int) error
}

// ClaudeProcess represents a running Claude Code process
type ClaudeProcess struct {
	ID          string
	Cmd         *exec.Cmd
	PTY         *os.File
	Status      session.Status
	OutputChan  chan string
	StatusChan  chan session.Status
	ErrorChan   chan error
	InputWriter io.Writer
	cancel      context.CancelFunc
	mutex       sync.RWMutex
}

// DefaultClaudeProcessManager implements ClaudeProcessManager
type DefaultClaudeProcessManager struct {
	ptyHandler PTYHandler
}

// NewClaudeProcessManager creates a new Claude process manager
func NewClaudeProcessManager(ptyHandler PTYHandler) *DefaultClaudeProcessManager {
	return &DefaultClaudeProcessManager{
		ptyHandler: ptyHandler,
	}
}

// Start starts a new Claude Code process
func (m *DefaultClaudeProcessManager) Start(workingDir string) (*ClaudeProcess, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Create Claude Code command
	cmd := exec.CommandContext(ctx, "claude", "code")
	cmd.Dir = workingDir

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"TERM=xterm-256color",
		"COLUMNS=80",
		"LINES=24",
	)

	// Create PTY
	ptmx, err := m.ptyHandler.Create(cmd)
	if err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create PTY: %w", err)
	}

	process := &ClaudeProcess{
		ID:          fmt.Sprintf("claude-%d", cmd.Process.Pid),
		Cmd:         cmd,
		PTY:         ptmx,
		Status:      session.StatusStarting,
		OutputChan:  make(chan string, 1000),
		StatusChan:  make(chan session.Status, 10),
		ErrorChan:   make(chan error, 10),
		InputWriter: ptmx,
		cancel:      cancel,
	}

	// Start output monitoring
	go m.monitorOutput(process)
	go m.monitorStatus(process)

	return process, nil
}

// Stop terminates a Claude Code process
func (m *DefaultClaudeProcessManager) Stop(process *ClaudeProcess) error {
	process.mutex.Lock()
	defer process.mutex.Unlock()

	// Cancel context to stop monitoring goroutines
	if process.cancel != nil {
		process.cancel()
	}

	// Close PTY
	if err := m.ptyHandler.Close(process.PTY); err != nil {
		return fmt.Errorf("failed to close PTY: %w", err)
	}

	// Terminate process if still running
	if process.Cmd.Process != nil {
		if err := process.Cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill process: %w", err)
		}
	}

	// Close channels
	close(process.OutputChan)
	close(process.StatusChan)
	close(process.ErrorChan)

	process.Status = session.StatusTerminated
	return nil
}

// SendInput sends input to the Claude Code process
func (m *DefaultClaudeProcessManager) SendInput(process *ClaudeProcess, data string) error {
	process.mutex.Lock()
	defer process.mutex.Unlock()

	if process.Status == session.StatusTerminated {
		return fmt.Errorf("cannot send input to terminated process")
	}

	// Add newline if not present
	if !strings.HasSuffix(data, "\n") {
		data += "\n"
	}

	_, err := process.InputWriter.Write([]byte(data))
	if err != nil {
		return fmt.Errorf("failed to write input: %w", err)
	}

	return nil
}

// ResizeTerminal resizes the terminal for the Claude Code process
func (m *DefaultClaudeProcessManager) ResizeTerminal(process *ClaudeProcess, cols, rows int) error {
	process.mutex.Lock()
	defer process.mutex.Unlock()

	if process.Status == session.StatusTerminated {
		return fmt.Errorf("cannot resize terminated process terminal")
	}

	return m.ptyHandler.SetSize(process.PTY, cols, rows)
}

// monitorOutput monitors output from the Claude Code process
func (m *DefaultClaudeProcessManager) monitorOutput(process *ClaudeProcess) {
	scanner := bufio.NewScanner(process.PTY)
	for scanner.Scan() {
		line := scanner.Text()

		select {
		case process.OutputChan <- line:
		default:
			// Channel is full, skip this output
		}
	}

	if err := scanner.Err(); err != nil {
		select {
		case process.ErrorChan <- fmt.Errorf("output monitoring error: %w", err):
		default:
		}
	}
}

// monitorStatus monitors the status of the Claude Code process
func (m *DefaultClaudeProcessManager) monitorStatus(process *ClaudeProcess) {
	// Patterns to detect different states
	patterns := map[*regexp.Regexp]session.Status{
		regexp.MustCompile(`Claude Code is ready`):                session.StatusIdle,
		regexp.MustCompile(`I'm working on your request`):         session.StatusAIRunning,
		regexp.MustCompile(`What would you like me to help with`): session.StatusWaitingInput,
		regexp.MustCompile(`ERROR|FATAL|Failed`):                  session.StatusError,
	}

	// Set initial status after startup delay
	time.AfterFunc(2*time.Second, func() {
		process.mutex.Lock()
		if process.Status == session.StatusStarting {
			process.Status = session.StatusIdle
			select {
			case process.StatusChan <- session.StatusIdle:
			default:
			}
		}
		process.mutex.Unlock()
	})

	// Monitor output for status changes
	for {
		select {
		case output := <-process.OutputChan:
			// Check output against patterns
			for pattern, status := range patterns {
				if pattern.MatchString(output) {
					process.mutex.Lock()
					if process.Status != status {
						process.Status = status
						select {
						case process.StatusChan <- status:
						default:
						}
					}
					process.mutex.Unlock()
					break
				}
			}
		case <-time.After(30 * time.Second):
			// Timeout - check if process is still alive
			if process.Cmd.ProcessState != nil && process.Cmd.ProcessState.Exited() {
				process.mutex.Lock()
				process.Status = session.StatusTerminated
				select {
				case process.StatusChan <- session.StatusTerminated:
				default:
				}
				process.mutex.Unlock()
				return
			}
		}
	}
}

// GetStatus safely gets the current process status
func (p *ClaudeProcess) GetStatus() session.Status {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.Status
}

// IsRunning returns true if the process is still running
func (p *ClaudeProcess) IsRunning() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return p.Status != session.StatusTerminated &&
		(p.Cmd.ProcessState == nil || !p.Cmd.ProcessState.Exited())
}
