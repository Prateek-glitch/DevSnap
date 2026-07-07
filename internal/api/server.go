package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/doctor"
	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/recovery"
	"github.com/devsnap-io/devsnap/internal/snapshot"
)

// Server encapsulates the HTTP API and its dependencies.
type Server struct {
	httpServer    *http.Server
	mux           *http.ServeMux
	logger        *slog.Logger
	registry      *plugin.Registry
	snapshotMgr   *snapshot.Manager
	captureEng    *engine.CaptureService
	restoreEng    *engine.RestoreEngine
	verifySvc     *engine.VerifyService
	doctorEng     *doctor.Engine
	diffEng       *diff.Engine
	recoveryMgr   *recovery.Manager

	// For background job tracking
	executionsMu sync.RWMutex
	executions   map[string]*ExecutionRecord
}

// Config defines the Server dependencies.
type Config struct {
	Port            string
	Logger          *slog.Logger
	Registry        *plugin.Registry
	SnapshotManager *snapshot.Manager
	CaptureEngine   *engine.CaptureService
	RestoreEngine   *engine.RestoreEngine
	VerifyService   *engine.VerifyService
	DoctorEngine    *doctor.Engine
	DiffEngine      *diff.Engine
	RecoveryManager *recovery.Manager
}

// NewServer creates a new API server.
func NewServer(cfg Config) *Server {
	s := &Server{
		mux:           http.NewServeMux(),
		logger:        cfg.Logger,
		registry:      cfg.Registry,
		snapshotMgr:   cfg.SnapshotManager,
		captureEng:    cfg.CaptureEngine,
		restoreEng:    cfg.RestoreEngine,
		verifySvc:     cfg.VerifyService,
		doctorEng:     cfg.DoctorEngine,
		diffEng:       cfg.DiffEngine,
		recoveryMgr:   cfg.RecoveryManager,
		executions:    make(map[string]*ExecutionRecord),
	}
	s.registerRoutes()
	s.httpServer = &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: s.corsMiddleware(s.loggingMiddleware(s.mux)),
	}
	return s
}

// Start runs the HTTP server in the background.
func (s *Server) Start() error {
	s.logger.Info("Starting DevSnap Local API Server", "port", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Stop gracefully shuts down the server.
func (s *Server) Stop(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// registerRoutes sets up all API endpoints.
func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/version", s.handleVersion)
	s.mux.HandleFunc("GET /api/v1/snapshots", s.handleListSnapshots)
	s.mux.HandleFunc("GET /api/v1/snapshots/", s.handleGetSnapshot) // Handles /api/v1/snapshots/{id}
	s.mux.HandleFunc("POST /api/v1/capture", s.handleCapture)
	s.mux.HandleFunc("POST /api/v1/restore", s.handleRestore)
	s.mux.HandleFunc("POST /api/v1/verify", s.handleVerify)
	s.mux.HandleFunc("POST /api/v1/doctor", s.handleDoctor)
	s.mux.HandleFunc("POST /api/v1/diff", s.handleDiff)
	s.mux.HandleFunc("POST /api/v1/recover", s.handleRecover)
	s.mux.HandleFunc("GET /api/v1/plugins", s.handlePlugins)
	s.mux.HandleFunc("GET /api/v1/executions", s.handleExecutions)
	s.mux.HandleFunc("GET /api/v1/executions/", s.handleGetExecution)
}

// loggingMiddleware adds basic structured logging to requests.
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.logger.Info("API Request", 
			"method", r.Method, 
			"path", r.URL.Path, 
			"duration", time.Since(start).String())
	})
}

// corsMiddleware adds basic CORS headers.
func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// respondJSON writes a JSON response to the writer.
func (s *Server) respondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
