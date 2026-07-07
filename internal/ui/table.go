package ui

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Table renders structured data in a clean, aligned table format.
//
// Example output:
//
//	  PLUGIN                STATUS       DURATION
//	  ─────────────────────────────────────────────
//	  apt                   captured     1.2s
//	  git                   captured     0.1s
//	  shell                 skipped      ─
type Table struct {
	writer  io.Writer
	headers []string
	rows    [][]string
	widths  []int
}

// NewTable creates a table with the given column headers.
func NewTable(headers ...string) *Table {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	return &Table{
		writer:  os.Stdout,
		headers: headers,
		widths:  widths,
	}
}

// SetWriter sets a custom output writer (useful for testing).
func (t *Table) SetWriter(w io.Writer) {
	t.writer = w
}

// AddRow adds a row to the table. The number of values should match
// the number of headers. Extra values are ignored; missing values
// are filled with empty strings.
func (t *Table) AddRow(values ...string) {
	row := make([]string, len(t.headers))
	for i := range row {
		if i < len(values) {
			row[i] = values[i]
			if len(values[i]) > t.widths[i] {
				t.widths[i] = len(values[i])
			}
		}
	}
	t.rows = append(t.rows, row)
}

// Render prints the table to the writer.
func (t *Table) Render() {
	if len(t.rows) == 0 {
		return
	}

	// Add padding to column widths
	for i := range t.widths {
		t.widths[i] += 4 // 4 spaces between columns
	}

	// Print headers
	var headerLine strings.Builder
	for i, h := range t.headers {
		headerLine.WriteString(fmt.Sprintf("%-*s", t.widths[i], Muted.Sprint(strings.ToUpper(h))))
	}
	fmt.Fprintf(t.writer, "  %s\n", headerLine.String())

	// Print separator
	totalWidth := 0
	for _, w := range t.widths {
		totalWidth += w
	}
	fmt.Fprintf(t.writer, "  %s\n", Muted.Sprint(strings.Repeat(SymbolDash, totalWidth)))

	// Print rows
	for _, row := range t.rows {
		var rowLine strings.Builder
		for i, val := range row {
			rowLine.WriteString(fmt.Sprintf("%-*s", t.widths[i], val))
		}
		fmt.Fprintf(t.writer, "  %s\n", rowLine.String())
	}
}
