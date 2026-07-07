// Package plugin provides the plugin registration and execution infrastructure.
//
// The Registry holds all registered plugins and provides lookup capabilities.
// The Executor runs plugins concurrently while respecting dependency ordering.
//
// Design decision: The registry uses compile-time registration via init()
// functions in each plugin package, called from plugins/registry.go.
// This is the same pattern used by database/sql drivers in the Go stdlib.
package plugin

import (
	"fmt"
	"sort"
	"sync"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// Registry holds all registered plugins and provides thread-safe lookup.
//
// The zero value is ready to use. Plugins are typically registered during
// init() but can also be registered explicitly in tests.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]types.Plugin
	order   []string // Insertion order for deterministic iteration
}

// NewRegistry creates an empty plugin registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[string]types.Plugin),
	}
}

// Register adds a plugin to the registry.
//
// It returns an error if a plugin with the same name is already registered.
// This prevents silent overwrites that could mask misconfiguration.
func (r *Registry) Register(p types.Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := p.Name()
	if name == "" {
		return fmt.Errorf("plugin name must not be empty")
	}

	if _, exists := r.plugins[name]; exists {
		return fmt.Errorf("plugin %q is already registered", name)
	}

	r.plugins[name] = p
	r.order = append(r.order, name)
	return nil
}

// MustRegister registers a plugin and panics on error.
// This is intended for use in init() functions where error handling
// is not practical and a duplicate registration indicates a bug.
func (r *Registry) MustRegister(p types.Plugin) {
	if err := r.Register(p); err != nil {
		panic(fmt.Sprintf("devsnap: %v", err))
	}
}

// Get returns the plugin with the given name, or an error if not found.
func (r *Registry) Get(name string) (types.Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.plugins[name]
	if !ok {
		return nil, fmt.Errorf("plugin %q is not registered", name)
	}
	return p, nil
}

// All returns all registered plugins in registration order.
func (r *Registry) All() []types.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]types.Plugin, 0, len(r.order))
	for _, name := range r.order {
		result = append(result, r.plugins[name])
	}
	return result
}

// Names returns the names of all registered plugins in sorted order.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, len(r.order))
	copy(names, r.order)
	sort.Strings(names)
	return names
}

// Count returns the number of registered plugins.
func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.plugins)
}

// Filter returns plugins that match the given predicate.
func (r *Registry) Filter(fn func(types.Plugin) bool) []types.Plugin {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []types.Plugin
	for _, name := range r.order {
		p := r.plugins[name]
		if fn(p) {
			result = append(result, p)
		}
	}
	return result
}

// FilterByPlatform returns plugins that support the given OS.
func (r *Registry) FilterByPlatform(os string) []types.Plugin {
	return r.Filter(func(p types.Plugin) bool {
		for _, platform := range p.Metadata().Platforms {
			if platform == os {
				return true
			}
		}
		return false
	})
}

// FilterByCategory returns plugins in the given category.
func (r *Registry) FilterByCategory(category types.PluginCategory) []types.Plugin {
	return r.Filter(func(p types.Plugin) bool {
		return p.Metadata().Category == category
	})
}

// Exclude returns a new set of plugins with the given names removed.
// This is used to apply the exclude_plugins configuration.
func (r *Registry) Exclude(names []string) []types.Plugin {
	excludeSet := make(map[string]struct{}, len(names))
	for _, name := range names {
		excludeSet[name] = struct{}{}
	}

	return r.Filter(func(p types.Plugin) bool {
		_, excluded := excludeSet[p.Name()]
		return !excluded
	})
}

// SupportsCapability checks if a plugin implements a specific capability.
func SupportsCapability(p types.Plugin, cap types.Capability) bool {
	switch cap {
	case types.CapabilityCapture:
		_, ok := p.(types.Capturer)
		return ok
	case types.CapabilityRestore:
		_, ok := p.(types.Restorer)
		return ok
	case types.CapabilityDoctor:
		_, ok := p.(types.Doctor)
		return ok
	case types.CapabilityVerify:
		_, ok := p.(types.Verifier)
		return ok
	case types.CapabilityDiff:
		_, ok := p.(types.Differ)
		return ok
	default:
		return false
	}
}

// FilterByCapability returns plugins that support the requested capability.
func (r *Registry) FilterByCapability(cap types.Capability) []types.Plugin {
	return r.Filter(func(p types.Plugin) bool {
		return SupportsCapability(p, cap)
	})
}
