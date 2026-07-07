// Package ui provides terminal output components for the DevSnap CLI.
//
// This package centralizes all terminal formatting — colors, spinners,
// tables, and structured logging — so that the rest of the codebase
// produces consistent, beautiful output without duplicating formatting logic.
//
// Design decision: We use fatih/color for cross-platform ANSI color support
// rather than hand-rolling escape codes. It correctly detects terminal
// capabilities and disables colors when piped or on dumb terminals.
package ui

import "github.com/fatih/color"

// Color palette for consistent CLI output.
// These are functions, not values, because fatih/color needs to check
// terminal capabilities at runtime.
var (
	// Primary brand color — used for the DevSnap name, success states
	Primary = color.New(color.FgCyan, color.Bold)

	// Success indicates a completed or positive state
	Success = color.New(color.FgGreen)

	// SuccessBold is used for prominent success messages
	SuccessBold = color.New(color.FgGreen, color.Bold)

	// Warning indicates a non-fatal issue
	Warning = color.New(color.FgYellow)

	// WarningBold is used for prominent warnings
	WarningBold = color.New(color.FgYellow, color.Bold)

	// Error indicates a failure
	Error = color.New(color.FgRed)

	// ErrorBold is used for prominent error messages
	ErrorBold = color.New(color.FgRed, color.Bold)

	// Info is used for informational messages
	Info = color.New(color.FgBlue)

	// Muted is used for secondary/less important text
	Muted = color.New(color.FgHiBlack)

	// Bold is used for emphasis without color
	Bold = color.New(color.Bold)

	// Header is used for section headers
	Header = color.New(color.FgMagenta, color.Bold)
)

// Symbols provides consistent Unicode symbols for CLI output.
// These degrade gracefully — the spinner package handles fallback
// for terminals that don't support Unicode.
const (
	SymbolSuccess  = "✓"
	SymbolFailure  = "✗"
	SymbolWarning  = "⚠"
	SymbolInfo     = "●"
	SymbolArrow    = "→"
	SymbolDot      = "·"
	SymbolBullet   = "•"
	SymbolCheck    = "✔"
	SymbolCross    = "✘"
	SymbolStar     = "★"
	SymbolBox      = "■"
	SymbolDash     = "─"
	SymbolPipe     = "│"
	SymbolCorner   = "└"
	SymbolTee      = "├"
	SymbolEllipsis = "…"
)
