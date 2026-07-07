package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/internal/buildinfo"
	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/google/uuid"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.respondJSON(w, http.StatusOK, NewResponse(map[string]string{"status": "ok"}))
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	s.respondJSON(w, http.StatusOK, NewResponse(map[string]string{"version": buildinfo.Version}))
}

func (s *Server) handlePlugins(w http.ResponseWriter, r *http.Request) {
	var plugins []map[string]any
	for _, p := range s.registry.All() {
		meta := p.Metadata()
		plugins = append(plugins, map[string]any{
			"name":        p.Name(),
			"description": meta.Description,
			"version":     meta.Version,
			"category":    meta.Category,
		})
	}
	s.respondJSON(w, http.StatusOK, NewResponse(plugins))
}

func (s *Server) handleListSnapshots(w http.ResponseWriter, r *http.Request) {
	if s.snapshotMgr == nil {
		s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("internal_error", "snapshot manager not configured"))
		return
	}
	snaps, err := s.snapshotMgr.List()
	if err != nil {
		s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("list_failed", err.Error()))
		return
	}
	s.respondJSON(w, http.StatusOK, NewResponse(snaps))
}

func (s *Server) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/snapshots/")
	if id == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "snapshot id required"))
		return
	}

	snap, _, err := s.snapshotMgr.Load(r.Context(), id)
	if err != nil {
		s.respondJSON(w, http.StatusNotFound, NewErrorResponse("not_found", err.Error()))
		return
	}
	s.respondJSON(w, http.StatusOK, NewResponse(snap))
}

func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tags    []string `json:"tags"`
		Notes   string   `json:"notes"`
		Plugins []string `json:"plugins"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		// Ignore empty body error for defaults
	}

	execID := uuid.New().String()
	record := &ExecutionRecord{
		ID:        execID,
		Type:      "capture",
		Status:    StatusPending,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	s.executionsMu.Lock()
	s.executions[execID] = record
	s.executionsMu.Unlock()

	go func() {
		s.executionsMu.Lock()
		record.Status = StatusRunning
		record.UpdatedAt = time.Now().UTC()
		s.executionsMu.Unlock()

		opts := engine.CaptureOptions{
			Tags:           req.Tags,
			Notes:          req.Notes,
			OnlyPlugins: req.Plugins,
		}

		snap, err := s.captureEng.Execute(context.Background(), opts)

		s.executionsMu.Lock()
		defer s.executionsMu.Unlock()
		record.UpdatedAt = time.Now().UTC()
		if err != nil {
			record.Status = StatusFailed
			record.Error = err.Error()
		} else {
			record.Status = StatusCompleted
			record.Result = snap
		}
	}()

	s.respondJSON(w, http.StatusAccepted, NewAcceptedResponse(execID))
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SnapshotID string   `json:"snapshot_id"`
		DryRun     bool     `json:"dry_run"`
		Force      bool     `json:"force"`
		Plugins    []string `json:"plugins"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "invalid JSON body"))
		return
	}
	if req.SnapshotID == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "snapshot_id is required"))
		return
	}

	execID := uuid.New().String()
	record := &ExecutionRecord{
		ID:        execID,
		Type:      "restore",
		Status:    StatusPending,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	s.executionsMu.Lock()
	s.executions[execID] = record
	s.executionsMu.Unlock()

	go func() {
		s.executionsMu.Lock()
		record.Status = StatusRunning
		record.UpdatedAt = time.Now().UTC()
		s.executionsMu.Unlock()

		opts := engine.RestoreOptions{
			SnapshotID: req.SnapshotID,
			DryRun:     req.DryRun,
			Force:      req.Force,
		}

		result, err := s.restoreEng.Execute(context.Background(), opts)

		s.executionsMu.Lock()
		defer s.executionsMu.Unlock()
		record.UpdatedAt = time.Now().UTC()
		if err != nil {
			record.Status = StatusFailed
			record.Error = err.Error()
		} else {
			record.Status = StatusCompleted
			record.Result = result
		}
	}()

	s.respondJSON(w, http.StatusAccepted, NewAcceptedResponse(execID))
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SnapshotID string `json:"snapshot_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SnapshotID == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "snapshot_id is required"))
		return
	}

	report, err := s.verifySvc.Execute(r.Context(), req.SnapshotID)
	if err != nil {
		s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("verify_failed", err.Error()))
		return
	}

	s.respondJSON(w, http.StatusOK, NewResponse(report))
}

func (s *Server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SnapshotID string `json:"snapshot_id"`
	}
	// Body is optional
	_ = json.NewDecoder(r.Body).Decode(&req)

	var trusted *types.Snapshot
	if req.SnapshotID != "" {
		snap, _, err := s.snapshotMgr.Load(r.Context(), req.SnapshotID)
		if err != nil {
			s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("snapshot_error", "Failed to load snapshot"))
			return
		}
		trusted = snap
	}

	report, err := s.doctorEng.Run(r.Context(), trusted)
	if err != nil {
		s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("doctor_failed", err.Error()))
		return
	}
	s.respondJSON(w, http.StatusOK, NewResponse(report))
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SnapshotA string `json:"snapshot_a"`
		SnapshotB string `json:"snapshot_b"`
		Current   bool   `json:"current"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "invalid JSON body"))
		return
	}

	if req.SnapshotA == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "snapshot_a is required"))
		return
	}

	snapA, _, err := s.snapshotMgr.Load(r.Context(), req.SnapshotA)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("snapshot_error", "failed to load snapshot_a"))
		return
	}

	if req.Current {
		report, err := s.diffEng.CompareCurrent(r.Context(), snapA)
		if err != nil {
			s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("diff_error", err.Error()))
			return
		}
		s.respondJSON(w, http.StatusOK, NewResponse(report))
		return
	}

	if req.SnapshotB == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "snapshot_b is required if current is false"))
		return
	}

	snapB, _, err := s.snapshotMgr.Load(r.Context(), req.SnapshotB)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("snapshot_error", "failed to load snapshot_b"))
		return
	}

	report, err := s.diffEng.CompareSnapshots(r.Context(), snapA, snapB)
	if err != nil {
		s.respondJSON(w, http.StatusInternalServerError, NewErrorResponse("diff_error", err.Error()))
		return
	}
	s.respondJSON(w, http.StatusOK, NewResponse(report))
}

func (s *Server) handleRecover(w http.ResponseWriter, r *http.Request) {
	// Not fully wired yet, stub for Sprint 11
	s.respondJSON(w, http.StatusNotImplemented, NewErrorResponse("not_implemented", "recover endpoint under construction"))
}

func (s *Server) handleExecutions(w http.ResponseWriter, r *http.Request) {
	s.executionsMu.RLock()
	defer s.executionsMu.RUnlock()
	
	var list []*ExecutionRecord
	for _, rec := range s.executions {
		list = append(list, rec)
	}
	s.respondJSON(w, http.StatusOK, NewResponse(list))
}

func (s *Server) handleGetExecution(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/executions/")
	if id == "" {
		s.respondJSON(w, http.StatusBadRequest, NewErrorResponse("invalid_request", "execution id required"))
		return
	}

	s.executionsMu.RLock()
	rec, exists := s.executions[id]
	s.executionsMu.RUnlock()

	if !exists {
		s.respondJSON(w, http.StatusNotFound, NewErrorResponse("not_found", "execution not found"))
		return
	}

	s.respondJSON(w, http.StatusOK, NewResponse(rec))
}
