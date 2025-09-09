// Package process provides process and PTY management for Claude Code sessions
package process

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"

	"github.com/creack/pty"
)

// PTYHandler interface defines methods for PTY management
type PTYHandler interface {
	Create(cmd *exec.Cmd) (*os.File, error)
	SetSize(ptyFile *os.File, cols, rows int) error
	Close(ptyFile *os.File) error
}

// DefaultPTYHandler implements PTYHandler using creack/pty
type DefaultPTYHandler struct{}

// NewPTYHandler creates a new PTY handler
func NewPTYHandler() *DefaultPTYHandler {
	return &DefaultPTYHandler{}
}

// Create creates a new PTY and starts the command
func (h *DefaultPTYHandler) Create(cmd *exec.Cmd) (*os.File, error) {
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to start PTY: %w", err)
	}

	return ptmx, nil
}

// SetSize sets the size of the PTY
func (h *DefaultPTYHandler) SetSize(ptyFile *os.File, cols, rows int) error {
	if ptyFile == nil {
		return fmt.Errorf("PTY file is nil")
	}

	size := struct {
		rows uint16
		cols uint16
		x    uint16
		y    uint16
	}{
		rows: uint16(rows),
		cols: uint16(cols),
	}

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		ptyFile.Fd(),
		syscall.TIOCSWINSZ,
		uintptr(unsafe.Pointer(&size)),
	)

	if errno != 0 {
		return fmt.Errorf("failed to set PTY size: %v", errno)
	}

	return nil
}

// Close closes the PTY
func (h *DefaultPTYHandler) Close(ptyFile *os.File) error {
	if ptyFile == nil {
		return nil
	}

	return ptyFile.Close()
}

// GetSize gets the current size of the PTY
func (h *DefaultPTYHandler) GetSize(ptyFile *os.File) (cols, rows int, err error) {
	if ptyFile == nil {
		return 0, 0, fmt.Errorf("PTY file is nil")
	}

	size := struct {
		rows uint16
		cols uint16
		x    uint16
		y    uint16
	}{}

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		ptyFile.Fd(),
		syscall.TIOCGWINSZ,
		uintptr(unsafe.Pointer(&size)),
	)

	if errno != 0 {
		return 0, 0, fmt.Errorf("failed to get PTY size: %v", errno)
	}

	return int(size.cols), int(size.rows), nil
}
