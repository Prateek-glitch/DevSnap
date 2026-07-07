package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	"log/slog"

	"github.com/devsnap-io/devsnap/internal/api"
	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/doctor"
	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/internal/executor"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/planner"
	"github.com/devsnap-io/devsnap/internal/recovery"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/validator"
	"github.com/spf13/cobra"
)

// NewServeCmd creates the serve command to run the local API.
func NewServeCmd() *cobra.Command {
	var port string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the local DevSnap API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			// Initialize all platform services
			snapManager := snapshot.NewManager(ctx.config.SnapshotDir)

			captureEng := engine.NewCaptureService(ctx.registry, snapManager, ctx.platform, ctx.config, ctx.logger)

			plannerService := planner.New(
				ctx.registry,
				snapManager,
				ctx.platform,
				ctx.logger,
				ctx.config.Capture.MaxConcurrency,
			)
			restoreExec := executor.NewExecutor(ctx.registry, &executor.FixedRetry{MaxAttempts: 3})
			restoreEng := engine.NewRestoreEngine(ctx.registry, snapManager, ctx.platform, ctx.config, ctx.logger, plannerService, restoreExec)

			val := validator.New()
			verifySvc := engine.NewVerifyService(snapManager, val, ctx.logger)

			insp := inspector.New(ctx.registry, ctx.config.Capture.MaxConcurrency)
			diffEng := diff.NewEngine(ctx.registry, insp)
			doctorEng := doctor.NewEngine(ctx.registry, insp, diffEng)

			journalDir := filepath.Join(ctx.config.DataDir, "journals")
			fileJournal, err := recovery.NewFileJournal(journalDir)
			if err != nil {
				return fmt.Errorf("initializing recovery journal: %w", err)
			}
			recoveryMgr := recovery.NewManager(fileJournal)

			// Setup and start the API server
			cfg := api.Config{
				Port:            port,
				Logger:          slog.Default(),
				Registry:        ctx.registry,
				SnapshotManager: snapManager,
				CaptureEngine:   captureEng,
				RestoreEngine:   restoreEng,
				VerifyService:   verifySvc,
				DoctorEngine:    doctorEng,
				DiffEngine:      diffEng,
				RecoveryManager: recoveryMgr,
			}

			server := api.NewServer(cfg)

			go func() {
				if err := server.Start(); err != nil {
					ctx.logger.Error("Server failed: %v", err)
				}
			}()

			// Wait for interrupt signal to gracefully shutdown the server
			quit := make(chan os.Signal, 1)
			signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
			<-quit

			ctx.logger.Info("Shutting down server...")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			
			if err := server.Stop(shutdownCtx); err != nil {
				return fmt.Errorf("server shutdown failed: %w", err)
			}

			ctx.logger.Info("Server stopped cleanly")
			return nil
		},
	}

	cmd.Flags().StringVarP(&port, "port", "p", "8080", "Port to run the API server on")
	return cmd
}
