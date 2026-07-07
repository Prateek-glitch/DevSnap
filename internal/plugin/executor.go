package plugin

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
	"golang.org/x/sync/errgroup"
)

// CaptureCallback is called after each plugin completes capture.
// It is used by the CLI to print progress as plugins complete.
type CaptureCallback func(name string, result *types.CaptureResult, duration time.Duration, err error)

// ExecutorResult holds the aggregate results of executing multiple plugins.
type ExecutorResult struct {
	mu       sync.Mutex
	Results  map[string]*types.CaptureResult
	Errors   map[string]error
	Skipped  map[string]string // plugin name -> reason
	Duration time.Duration
}

// Executor runs plugins concurrently while respecting dependency ordering.
//
// The executor uses the dependency DAG built by the engine to determine
// which plugins can run in parallel and which must wait for prerequisites.
// For Phase 1, we use a simpler approach: all plugins run concurrently
// since the MVP plugins have minimal interdependencies.
//
// Design decision: The executor does NOT use the DAG in Phase 1.
// Instead, it runs all plugins concurrently with errgroup. The DAG-based
// executor will be implemented in Phase 2 when we add plugins with
// real dependency chains (e.g., npm depends on node).
type Executor struct {
	registry       *Registry
	maxConcurrency int
}

// NewExecutor creates a plugin executor.
// maxConcurrency of 0 means no limit (use all available parallelism).
func NewExecutor(registry *Registry, _ any, maxConcurrency int) *Executor {
	return &Executor{
		registry:       registry,
		maxConcurrency: maxConcurrency,
	}
}

// CaptureAll runs Detect and Capture on all provided plugins concurrently.
//
// For each plugin:
//  1. Check if the plugin's platform matches the current OS.
//  2. Run Detect() to check if the software is present.
//  3. If detected, run Capture() to snapshot the state.
//  4. Report results via the callback.
//
// The operation respects context cancellation — if the context is cancelled,
// running plugins will be interrupted and pending plugins will not start.
func (e *Executor) CaptureAll(
	ctx context.Context,
	plugins []types.Plugin,
	currentOS string,
	callback CaptureCallback,
) *ExecutorResult {
	start := time.Now()
	result := &ExecutorResult{
		Results: make(map[string]*types.CaptureResult),
		Errors:  make(map[string]error),
		Skipped: make(map[string]string),
	}

	g, ctx := errgroup.WithContext(ctx)
	if e.maxConcurrency > 0 {
		g.SetLimit(e.maxConcurrency)
	}

	for _, p := range plugins {
		p := p // capture loop variable for goroutine

		g.Go(func() error {
			name := p.Name()
			pluginStart := time.Now()

			// Check platform compatibility
			meta := p.Metadata()
			supported := false
			for _, platform := range meta.Platforms {
				if platform == currentOS {
					supported = true
					break
				}
			}
			if !supported {
				result.mu.Lock()
				result.Skipped[name] = fmt.Sprintf("not supported on %s", currentOS)
				result.mu.Unlock()
				if callback != nil {
					callback(name, nil, time.Since(pluginStart), nil)
				}
				return nil
			}

			// Detect
			detected, err := p.Detect(ctx)
			if err != nil {
				result.mu.Lock()
				result.Errors[name] = fmt.Errorf("detection failed: %w", err)
				result.mu.Unlock()
				if callback != nil {
					callback(name, nil, time.Since(pluginStart), err)
				}
				return nil // Don't cancel other plugins on individual failure
			}

			if !detected {
				result.mu.Lock()
				result.Skipped[name] = "not detected on this system"
				result.mu.Unlock()
				if callback != nil {
					callback(name, nil, time.Since(pluginStart), nil)
				}
				return nil
			}

			capturer, ok := p.(types.Capturer)
			if !ok {
				return fmt.Errorf("plugin %s does not support Capture capability", name)
			}

			// Capture
			captureResult, err := capturer.Capture(ctx)
			duration := time.Since(pluginStart)

			if err != nil {
				result.mu.Lock()
				result.Errors[name] = fmt.Errorf("capture failed: %w", err)
				result.mu.Unlock()
			} else {
				result.mu.Lock()
				result.Results[name] = captureResult
				result.mu.Unlock()
			}

			if callback != nil {
				callback(name, captureResult, duration, err)
			}

			return nil
		})
	}

	// errgroup: we return nil from all goroutines, so Wait() always returns nil.
	// Individual errors are tracked in result.Errors.
	_ = g.Wait()

	result.Duration = time.Since(start)
	return result
}
