package ui

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Logger provides structured, colorized logging for CLI output.
//
// It is NOT a replacement for Go's log/slog — it is specifically designed
// for user-facing CLI output. Internal application logging should use slog
// or similar structured loggers.
//
// Logger is safe for concurrent use. Multiple goroutines (e.g., concurrent
// plugin execution) can write to the same Logger without interleaving output.
type Logger struct {
	mu      sync.Mutex
	writer  io.Writer
	verbose bool
}

// NewLogger creates a Logger that writes to the given writer.
// If verbose is true, debug-level messages are printed.
func NewLogger(writer io.Writer, verbose bool) *Logger {
	return &Logger{
		writer:  writer,
		verbose: verbose,
	}
}

// DefaultLogger creates a Logger that writes to stdout.
func DefaultLogger(verbose bool) *Logger {
	return NewLogger(os.Stdout, verbose)
}

// SetVerbose enables or disables verbose output.
func (l *Logger) SetVerbose(v bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.verbose = v
}

// Info prints an informational message.
func (l *Logger) Info(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Info.Sprint(SymbolInfo), msg)
}

// Success prints a success message.
func (l *Logger) Success(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Success.Sprint(SymbolSuccess), msg)
}

// Warn prints a warning message.
func (l *Logger) Warn(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Warning.Sprint(SymbolWarning), msg)
}

// Error prints an error message.
func (l *Logger) Error(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Error.Sprint(SymbolFailure), msg)
}

// Debug prints a message only when verbose mode is enabled.
func (l *Logger) Debug(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.verbose {
		return
	}
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Muted.Sprint(SymbolDot), Muted.Sprint(msg))
}

// Step prints a named step with an arrow prefix.
// Used for showing progress through a multi-step operation.
func (l *Logger) Step(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "  %s %s\n", Primary.Sprint(SymbolArrow), msg)
}

// Header prints a prominent section header.
func (l *Logger) Header(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(l.writer, "\n  %s\n", Header.Sprint(msg))
}

// Blank prints an empty line for spacing.
func (l *Logger) Blank() {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintln(l.writer)
}

// Duration formats a duration for display.
func Duration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%dµs", d.Microseconds())
	}
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}

// PluginResult prints a single plugin result line.
// Example: "  ✓ git                    captured    0.1s"
func (l *Logger) PluginResult(name string, status string, duration time.Duration, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	symbol := Success.Sprint(SymbolSuccess)
	statusStr := Success.Sprint(status)
	if err != nil {
		symbol = Error.Sprint(SymbolFailure)
		statusStr = Error.Sprint(status)
	} else if status == "skipped" {
		symbol = Muted.Sprint(SymbolDash)
		statusStr = Muted.Sprint(status)
	}

	dur := Muted.Sprintf("(%s)", Duration(duration))
	fmt.Fprintf(l.writer, "  %s %-24s %s %s\n", symbol, name, statusStr, dur)
}
