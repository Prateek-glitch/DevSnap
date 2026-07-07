package observability

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"log/slog"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

func TestRotatingLogger(t *testing.T) {
	dir := t.TempDir()
	
	cfg := LogConfig{
		Dir:        dir,
		MaxSizeMB:  1,
		MaxAgeDays: 1,
		MaxBackups: 2,
		Level:      slog.LevelDebug,
	}

	logger, err := NewLogger(cfg)
	assert.NoError(t, err)

	// Write enough to force a rotation if MaxSizeMB was very small,
	// but here we just test structured JSON output and Execution ID.
	execLogger := logger.WithExecution("exec-123")
	execLogger.Info("Test message", "key", "value")

	time.Sleep(100 * time.Millisecond) // wait for write

	files, _ := os.ReadDir(dir)
	assert.NotEmpty(t, files)

	content, _ := os.ReadFile(filepath.Join(dir, files[0].Name()))
	assert.Contains(t, string(content), "Test message")
	assert.Contains(t, string(content), "exec-123")
	assert.Contains(t, string(content), "key")
	assert.Contains(t, string(content), "value")

	var logEntry map[string]any
	err = json.Unmarshal([]byte(strings.Split(string(content), "\n")[0]), &logEntry)
	assert.NoError(t, err)
	assert.Equal(t, "INFO", logEntry["level"])
}

func TestEventBus(t *testing.T) {
	bus := NewEventBus()
	
	var wg sync.WaitGroup
	wg.Add(1)
	
	var received Event
	
	sub := &mockSubscriber{
		handler: func(e Event) {
			received = e
			wg.Done()
		},
	}
	
	bus.Subscribe(EventCaptureStarted, sub)
	
	bus.Publish(Event{
		ID:          "event-1",
		ExecutionID: "exec-1",
		Type:        EventCaptureStarted,
		Timestamp:   time.Now(),
	})
	
	wg.Wait()
	
	assert.Equal(t, "event-1", received.ID)
	assert.Equal(t, "exec-1", received.ExecutionID)
	assert.Equal(t, EventCaptureStarted, received.Type)
}

type mockSubscriber struct {
	handler func(e Event)
}

func (m *mockSubscriber) OnEvent(e Event) {
	m.handler(e)
}

func TestMetrics(t *testing.T) {
	metrics := NewInMemoryMetrics()
	
	metrics.RecordDuration("exec-1", "PluginDuration", 100*time.Millisecond)
	metrics.IncrementCounter("exec-1", "Retries")
	metrics.IncrementCounter("exec-1", "Retries")
	
	m := metrics.GetMetrics("exec-1")
	
	assert.Equal(t, 100*time.Millisecond, m["PluginDuration"])
	assert.Equal(t, 2, m["Retries"])
	
	m2 := metrics.GetMetrics("exec-2")
	assert.Empty(t, m2)
}

func TestDiagnosticBundle(t *testing.T) {
	dir := t.TempDir()
	logDir := filepath.Join(dir, "logs")
	os.Mkdir(logDir, 0755)
	
	os.WriteFile(filepath.Join(logDir, "devsnap-1.log"), []byte("log content"), 0644)
	
	reg := plugin.NewRegistry()
	cfg := config.Default(dir)
	pinfo := &platform.Info{
		PlatformInfo: types.PlatformInfo{
			OS:   "linux",
			Arch: "amd64",
		},
	}
	
	d := NewDiagnoser(reg, cfg, pinfo, logDir)
	
	outZip := filepath.Join(dir, "support.zip")
	err := d.GenerateBundle(context.Background(), outZip)
	
	assert.NoError(t, err)
	
	info, err := os.Stat(outZip)
	assert.NoError(t, err)
	assert.True(t, info.Size() > 0)
}
