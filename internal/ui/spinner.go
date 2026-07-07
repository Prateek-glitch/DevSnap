package ui

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Spinner provides a simple animated progress indicator for long-running
// operations. It runs in a background goroutine and is safe for concurrent use.
//
// Usage:
//
//	s := ui.NewSpinner("Capturing packages")
//	s.Start()
//	defer s.Stop()
//	// ... do work ...
//	s.Stop() // idempotent
type Spinner struct {
	mu      sync.Mutex
	writer  io.Writer
	message string
	active  bool
	done    chan struct{}
	frames  []string
}

// spinnerFrames defines the animation frames for the spinner.
// Using braille characters for a smooth, modern look.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// NewSpinner creates a spinner with the given message.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		writer:  os.Stdout,
		message: message,
		frames:  spinnerFrames,
		done:    make(chan struct{}),
	}
}

// Start begins the spinner animation in a background goroutine.
// Calling Start on an already-running spinner is a no-op.
func (s *Spinner) Start() {
	s.mu.Lock()
	if s.active {
		s.mu.Unlock()
		return
	}
	s.active = true
	s.done = make(chan struct{})
	s.mu.Unlock()

	go s.animate()
}

// Stop halts the spinner animation and clears the line.
// Calling Stop on an already-stopped spinner is a no-op.
func (s *Spinner) Stop() {
	s.mu.Lock()
	if !s.active {
		s.mu.Unlock()
		return
	}
	s.active = false
	s.mu.Unlock()
	close(s.done)

	// Clear the spinner line
	fmt.Fprintf(s.writer, "\r\033[K")
}

// StopWith halts the spinner and prints a final message.
func (s *Spinner) StopWith(symbol, message string) {
	s.Stop()
	fmt.Fprintf(s.writer, "  %s %s\n", symbol, message)
}

// StopSuccess halts the spinner and prints a success message.
func (s *Spinner) StopSuccess(message string) {
	s.StopWith(Success.Sprint(SymbolSuccess), message)
}

// StopFail halts the spinner and prints a failure message.
func (s *Spinner) StopFail(message string) {
	s.StopWith(Error.Sprint(SymbolFailure), message)
}

// UpdateMessage changes the spinner's message while it's running.
func (s *Spinner) UpdateMessage(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.message = msg
}

// animate runs the spinner animation loop.
func (s *Spinner) animate() {
	ticker := time.NewTicker(80 * time.Millisecond)
	defer ticker.Stop()

	i := 0
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.mu.Lock()
			frame := Primary.Sprint(s.frames[i%len(s.frames)])
			msg := s.message
			s.mu.Unlock()

			fmt.Fprintf(s.writer, "\r  %s %s", frame, msg)
			i++
		}
	}
}
