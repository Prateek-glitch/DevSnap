package observability

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
)

type DiagnosticBundle struct {
	Timestamp      time.Time
	Version        string
	Platform       *types.PlatformInfo
	Config         *config.Config
	PluginStatuses []PluginHealth
	SystemInfo     map[string]string
}

type PluginHealth struct {
	Name            string
	Version         string
	Status          string
	LastError       string
	Capabilities    []string
}

type Diagnoser struct {
	registry *plugin.Registry
	config   *config.Config
	platform *platform.Info
	logDir   string
}

func NewDiagnoser(registry *plugin.Registry, cfg *config.Config, p *platform.Info, logDir string) *Diagnoser {
	return &Diagnoser{
		registry: registry,
		config:   cfg,
		platform: p,
		logDir:   logDir,
	}
}

func (d *Diagnoser) GenerateBundle(ctx context.Context, outputPath string) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating bundle file: %w", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	defer zw.Close()

	// 1. Generate Diagnostic JSON
	if err := d.writeDiagnostics(zw); err != nil {
		return fmt.Errorf("writing diagnostics: %w", err)
	}

	// 2. Include Logs
	if err := d.writeLogs(zw); err != nil {
		return fmt.Errorf("writing logs: %w", err)
	}

	// 3. Include redacted configuration (redacting is done via custom marshal or simple copy without secrets)
	// For now, config doesn't have secrets in phase 1, but we can write it.
	
	return nil
}

func (d *Diagnoser) writeDiagnostics(zw *zip.Writer) error {
	bundle := DiagnosticBundle{
		Timestamp:  time.Now(),
		Version:    "1.0.0", // Hardcoded for now, normally from buildinfo
		Platform:   &d.platform.PlatformInfo,
		Config:     d.config, // Assumes config contains no raw secrets
		SystemInfo: map[string]string{
			"GoVersion": runtime.Version(),
			"NumCPU":    fmt.Sprintf("%d", runtime.NumCPU()),
			"OS":        runtime.GOOS,
			"Arch":      runtime.GOARCH,
		},
	}

	plugins := d.registry.All()
	for _, p := range plugins {
		health := PluginHealth{
			Name:    p.Name(),
			Version: p.Metadata().Version,
			Status:  "OK",
		}
		// If plugin supports diagnostic capabilities, check them here
		bundle.PluginStatuses = append(bundle.PluginStatuses, health)
	}

	w, err := zw.Create("diagnostics.json")
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(bundle)
}

func (d *Diagnoser) writeLogs(zw *zip.Writer) error {
	files, err := os.ReadDir(d.logDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}
		
		logPath := filepath.Join(d.logDir, file.Name())
		f, err := os.Open(logPath)
		if err != nil {
			continue
		}
		
		w, err := zw.Create(filepath.Join("logs", file.Name()))
		if err != nil {
			f.Close()
			return err
		}
		
		if _, err := io.Copy(w, f); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
	return nil
}
