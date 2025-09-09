package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Status represents the current state of a process
type Status string

const (
	// StatusStarting indicates the process is initializing
	StatusStarting Status = "starting"
	// StatusIdle indicates the process is idle and ready for input
	StatusIdle Status = "idle"
	// StatusAIRunning indicates the AI is processing
	StatusAIRunning Status = "ai_running"
	// StatusWaitingInput indicates the process is waiting for user input
	StatusWaitingInput Status = "waiting_input"
	// StatusError indicates the process has encountered an error
	StatusError Status = "error"
	// StatusTerminated indicates the process has been terminated
	StatusTerminated Status = "terminated"
)

// Interface defines the methods for interacting with a Claude Code process
type Interface interface {
	GetID() string
	GetStatus() Status
	GetOutputChan() <-chan string
	GetStatusChan() <-chan Status
	GetErrorChan() <-chan error
}

// Manager interface defines methods for managing Claude Code processes
type Manager interface {
	Start(workingDir, command, execPath string) (Interface, error)
	Stop(process Interface) error
	SendInput(process Interface, data string) error
	ResizeTerminal(process Interface, cols, rows int) error
}

// ClaudeProcess represents a running Claude Code process
type ClaudeProcess struct {
	ID          string
	Cmd         *exec.Cmd
	PTY         *os.File
	Status      Status
	OutputChan  chan string
	StatusChan  chan Status
	ErrorChan   chan error
	InputWriter io.Writer
	cancel      context.CancelFunc
	mutex       sync.RWMutex
}

// GetID returns the process ID
func (p *ClaudeProcess) GetID() string {
	return p.ID
}

// GetStatus returns the current process status
func (p *ClaudeProcess) GetStatus() Status {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	return p.Status
}

// GetOutputChan returns the output channel
func (p *ClaudeProcess) GetOutputChan() <-chan string {
	return p.OutputChan
}

// GetStatusChan returns the status channel
func (p *ClaudeProcess) GetStatusChan() <-chan Status {
	return p.StatusChan
}

// GetErrorChan returns the error channel
func (p *ClaudeProcess) GetErrorChan() <-chan error {
	return p.ErrorChan
}

// DefaultManager implements Manager
type DefaultManager struct {
	ptyHandler PTYHandler
	processes  map[string]*ClaudeProcess
	mutex      sync.RWMutex
}

// NewManager creates a new Claude process manager
func NewManager(ptyHandler PTYHandler) *DefaultManager {
	return &DefaultManager{
		ptyHandler: ptyHandler,
		processes:  make(map[string]*ClaudeProcess),
	}
}

// Start starts a new Claude Code process
func (m *DefaultManager) Start(workingDir, command, execPath string) (Interface, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Determine the command to run
	cmdPath := command
	if execPath != "" {
		cmdPath = filepath.Join(execPath, command)
	}

	// Create Claude Code command
	cmd := exec.CommandContext(ctx, cmdPath)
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
		Status:      StatusStarting,
		OutputChan:  make(chan string, 1000),
		StatusChan:  make(chan Status, 10),
		ErrorChan:   make(chan error, 10),
		InputWriter: ptmx,
		cancel:      cancel,
	}

	// Store process in manager
	m.mutex.Lock()
	m.processes[process.ID] = process
	m.mutex.Unlock()

	// Start output monitoring
	go m.monitorOutput(process)
	go m.monitorStatus(process)

	return process, nil
}

// Stop terminates a Claude Code process
func (m *DefaultManager) Stop(process Interface) error {
	// Cast to concrete type to access internal fields
	claudeProcess, ok := process.(*ClaudeProcess)
	if !ok {
		return fmt.Errorf("invalid process type")
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Remove from processes map
	delete(m.processes, claudeProcess.ID)
	claudeProcess.mutex.Lock()
	defer claudeProcess.mutex.Unlock()

	// Cancel context to stop monitoring goroutines
	if claudeProcess.cancel != nil {
		claudeProcess.cancel()
	}

	// Close PTY
	if err := m.ptyHandler.Close(claudeProcess.PTY); err != nil {
		return fmt.Errorf("failed to close PTY: %w", err)
	}

	// Terminate process if still running
	if claudeProcess.Cmd.Process != nil {
		if err := claudeProcess.Cmd.Process.Kill(); err != nil {
			return fmt.Errorf("failed to kill process: %w", err)
		}
	}

	// Close channels
	close(claudeProcess.OutputChan)
	close(claudeProcess.StatusChan)
	close(claudeProcess.ErrorChan)

	claudeProcess.Status = StatusTerminated
	return nil
}

// SendInput sends input to the Claude Code process
func (m *DefaultManager) SendInput(process Interface, data string) error {
	claudeProcess, ok := process.(*ClaudeProcess)
	if !ok {
		return fmt.Errorf("invalid process type")
	}
	claudeProcess.mutex.Lock()
	defer claudeProcess.mutex.Unlock()

	if claudeProcess.Status == StatusTerminated {
		return fmt.Errorf("cannot send input to terminated process")
	}

	// Add newline if not present
	if !strings.HasSuffix(data, "\n") {
		data += "\n"
	}

	_, err := claudeProcess.InputWriter.Write([]byte(data))
	if err != nil {
		return fmt.Errorf("failed to write input: %w", err)
	}

	return nil
}

// ResizeTerminal resizes the terminal for the Claude Code process
func (m *DefaultManager) ResizeTerminal(process Interface, cols, rows int) error {
	claudeProcess, ok := process.(*ClaudeProcess)
	if !ok {
		return fmt.Errorf("invalid process type")
	}
	claudeProcess.mutex.Lock()
	defer claudeProcess.mutex.Unlock()

	if claudeProcess.Status == StatusTerminated {
		return fmt.Errorf("cannot resize terminated process terminal")
	}

	return m.ptyHandler.SetSize(claudeProcess.PTY, cols, rows)
}

// monitorOutput monitors output from the Claude Code process
func (m *DefaultManager) monitorOutput(process *ClaudeProcess) {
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
func (m *DefaultManager) monitorStatus(process *ClaudeProcess) {
	// Patterns to detect different states
	patterns := map[*regexp.Regexp]Status{
		regexp.MustCompile(`Claude Code is ready`):                StatusIdle,
		regexp.MustCompile(`I'm working on your request`):         StatusAIRunning,
		regexp.MustCompile(`What would you like me to help with`): StatusWaitingInput,
		regexp.MustCompile(`ERROR|FATAL|Failed`):                  StatusError,
	}

	// Set initial status after startup delay
	time.AfterFunc(2*time.Second, func() {
		process.mutex.Lock()
		if process.Status == StatusStarting {
			process.Status = StatusIdle
			select {
			case process.StatusChan <- StatusIdle:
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
				process.Status = StatusTerminated
				select {
				case process.StatusChan <- StatusTerminated:
				default:
				}
				process.mutex.Unlock()
				return
			}
		}
	}
}

// IsRunning returns true if the process is still running
func (p *ClaudeProcess) IsRunning() bool {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	return p.Status != StatusTerminated &&
		(p.Cmd.ProcessState == nil || !p.Cmd.ProcessState.Exited())
}
