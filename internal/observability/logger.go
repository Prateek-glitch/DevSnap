package observability

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type LogConfig struct {
	Dir        string
	MaxSizeMB  int
	MaxAgeDays int
	MaxBackups int
	Level      slog.Level
}

type RotatingWriter struct {
	mu         sync.Mutex
	config     LogConfig
	current    *os.File
	currentSize int64
}

func NewRotatingWriter(cfg LogConfig) (*RotatingWriter, error) {
	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		return nil, err
	}
	rw := &RotatingWriter{config: cfg}
	if err := rw.rotate(); err != nil {
		return nil, err
	}
	return rw, nil
}

func (rw *RotatingWriter) Write(p []byte) (n int, err error) {
	rw.mu.Lock()
	defer rw.mu.Unlock()

	if rw.current == nil || rw.currentSize+int64(len(p)) > int64(rw.config.MaxSizeMB)*1024*1024 {
		if err := rw.rotateUnsafe(); err != nil {
			return 0, err
		}
	}
	n, err = rw.current.Write(p)
	rw.currentSize += int64(n)
	return n, err
}

func (rw *RotatingWriter) rotate() error {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	return rw.rotateUnsafe()
}

func (rw *RotatingWriter) rotateUnsafe() error {
	if rw.current != nil {
		rw.current.Close()
	}

	name := fmt.Sprintf("devsnap-%s.log", time.Now().Format("2006-01-02T15-04-05"))
	path := filepath.Join(rw.config.Dir, name)

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	rw.current = f
	rw.currentSize = 0

	go rw.cleanup()
	return nil
}

func (rw *RotatingWriter) cleanup() {
	files, err := os.ReadDir(rw.config.Dir)
	if err != nil {
		return
	}

	var logFiles []os.DirEntry
	for _, f := range files {
		if !f.IsDir() && strings.HasPrefix(f.Name(), "devsnap-") && strings.HasSuffix(f.Name(), ".log") {
			logFiles = append(logFiles, f)
		}
	}

	sort.Slice(logFiles, func(i, j int) bool {
		infoI, _ := logFiles[i].Info()
		infoJ, _ := logFiles[j].Info()
		if infoI == nil || infoJ == nil {
			return false
		}
		return infoI.ModTime().After(infoJ.ModTime())
	})

	now := time.Now()
	for i, f := range logFiles {
		info, err := f.Info()
		if err != nil {
			continue
		}
		
		path := filepath.Join(rw.config.Dir, f.Name())
		
		if i >= rw.config.MaxBackups {
			os.Remove(path)
			continue
		}
		
		if rw.config.MaxAgeDays > 0 && now.Sub(info.ModTime()) > time.Duration(rw.config.MaxAgeDays)*24*time.Hour {
			os.Remove(path)
		}
	}
}

// Logger wraps slog for structured logging.
type Logger struct {
	*slog.Logger
	writer io.Writer
}

func NewLogger(cfg LogConfig) (*Logger, error) {
	writer, err := NewRotatingWriter(cfg)
	if err != nil {
		return nil, err
	}

	opts := &slog.HandlerOptions{
		Level: cfg.Level,
	}
	handler := slog.NewJSONHandler(writer, opts)
	return &Logger{
		Logger: slog.New(handler),
		writer: writer,
	}, nil
}

func (l *Logger) WithExecution(id string) *slog.Logger {
	return l.Logger.With(slog.String("execution_id", id))
}
