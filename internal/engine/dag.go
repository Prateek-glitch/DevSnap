// Package engine contains the core orchestration logic for DevSnap operations.
//
// The engine layer sits between the CLI (presentation) and plugins (data).
// It handles dependency ordering, concurrent execution, and result aggregation.
package engine

import (
	"fmt"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// DAG represents a directed acyclic graph of plugin dependencies.
//
// It is used to determine the execution order for capture and restore
// operations. Plugins declare their dependencies via Dependencies(),
// and the DAG ensures they execute in the correct order.
//
// Design decision: We build the DAG fresh for each operation rather than
// caching it. This is negligible cost (microseconds for <100 plugins)
// and avoids stale state if plugins are dynamically filtered.
type DAG struct {
	// adjacency maps a plugin name to the names of plugins it depends on.
	adjacency map[string][]string

	// nodes is the set of all plugin names in the graph.
	nodes map[string]struct{}
}

// NewDAG creates a dependency DAG from the given plugins.
func NewDAG(plugins []types.Plugin) *DAG {
	d := &DAG{
		adjacency: make(map[string][]string),
		nodes:     make(map[string]struct{}),
	}

	for _, p := range plugins {
		name := p.Name()
		d.nodes[name] = struct{}{}
		deps := p.Dependencies()
		if len(deps) > 0 {
			d.adjacency[name] = deps
		}
	}

	return d
}

// Validate checks the DAG for issues:
//   - Cycles (which would cause deadlocks)
//   - Missing dependencies (plugin depends on unregistered plugin)
//
// Returns nil if the DAG is valid.
func (d *DAG) Validate() error {
	// Check for missing dependencies
	for node, deps := range d.adjacency {
		for _, dep := range deps {
			if _, exists := d.nodes[dep]; !exists {
				return fmt.Errorf(
					"plugin %q depends on %q, which is not registered",
					node, dep,
				)
			}
		}
	}

	// Check for cycles using DFS with coloring
	// white = unvisited, gray = in progress, black = finished
	const (
		white = 0
		gray  = 1
		black = 2
	)

	colors := make(map[string]int)
	for node := range d.nodes {
		colors[node] = white
	}

	var visit func(string) error
	visit = func(node string) error {
		colors[node] = gray

		for _, dep := range d.adjacency[node] {
			switch colors[dep] {
			case gray:
				return fmt.Errorf("dependency cycle detected: %s → %s", node, dep)
			case white:
				if err := visit(dep); err != nil {
					return err
				}
			}
		}

		colors[node] = black
		return nil
	}

	for node := range d.nodes {
		if colors[node] == white {
			if err := visit(node); err != nil {
				return err
			}
		}
	}

	return nil
}

// TopologicalSort returns the plugins in dependency order.
// Plugins with no dependencies come first. Plugins that depend on
// others come after their dependencies.
//
// Precondition: Validate() must pass before calling this method.
func (d *DAG) TopologicalSort() ([]string, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	visited := make(map[string]bool)
	var result []string

	var visit func(string)
	visit = func(node string) {
		if visited[node] {
			return
		}
		visited[node] = true

		// Visit dependencies first
		for _, dep := range d.adjacency[node] {
			visit(dep)
		}

		result = append(result, node)
	}

	for node := range d.nodes {
		visit(node)
	}

	return result, nil
}

// IndependentGroups returns sets of plugins that can execute concurrently.
// Each group contains plugins whose dependencies have all been satisfied
// by previous groups.
//
// This is used by the executor to maximize parallelism while respecting
// dependency ordering.
func (d *DAG) IndependentGroups() ([][]string, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}

	// Kahn's algorithm for level-based topological sort
	inDegree := make(map[string]int)
	for node := range d.nodes {
		inDegree[node] = 0
	}


	// Recompute: for each node, count how many dependencies it has
	for node := range d.nodes {
		inDegree[node] = len(d.adjacency[node])
	}

	var groups [][]string
	completed := make(map[string]bool)

	for len(completed) < len(d.nodes) {
		// Find all nodes with no unsatisfied dependencies
		var group []string
		for node := range d.nodes {
			if completed[node] {
				continue
			}

			allSatisfied := true
			for _, dep := range d.adjacency[node] {
				if !completed[dep] {
					allSatisfied = false
					break
				}
			}

			if allSatisfied {
				group = append(group, node)
			}
		}

		if len(group) == 0 {
			// This shouldn't happen if Validate() passed, but guard against it
			return nil, fmt.Errorf("internal error: no progress in DAG grouping")
		}

		groups = append(groups, group)
		for _, node := range group {
			completed[node] = true
		}
	}

	return groups, nil
}
