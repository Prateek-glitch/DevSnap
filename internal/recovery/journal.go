package recovery

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type FileJournal struct {
	mu  sync.Mutex
	dir string
}

func NewFileJournal(dir string) (*FileJournal, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &FileJournal{dir: dir}, nil
}

func (j *FileJournal) Append(entry JournalEntry) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	path := filepath.Join(j.dir, fmt.Sprintf("%s.journal", entry.ExecutionID))
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	// fsync for durability
	return f.Sync()
}

func (j *FileJournal) ReadExecution(executionID string) ([]JournalEntry, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	path := filepath.Join(j.dir, fmt.Sprintf("%s.journal", executionID))
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var entries []JournalEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry JournalEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, fmt.Errorf("corrupted journal entry: %w", err)
		}
		entries = append(entries, entry)
	}
	return entries, scanner.Err()
}

func (j *FileJournal) ListExecutions() ([]string, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	files, err := os.ReadDir(j.dir)
	if err != nil {
		return nil, err
	}

	var executions []string
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".journal") {
			executions = append(executions, strings.TrimSuffix(f.Name(), ".journal"))
		}
	}
	return executions, nil
}
