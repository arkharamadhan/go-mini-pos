package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpController "github.com/arkharamadhan/go-mini-pos/internal/controller/http"
	"github.com/arkharamadhan/go-mini-pos/internal/database"
	"github.com/arkharamadhan/go-mini-pos/internal/entity"
	"github.com/arkharamadhan/go-mini-pos/utils/httpresponse"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start HTTP API server",
	RunE:  runServer,
}

func init() {
	RootCmd.AddCommand(serverCmd)
}

func runServer(cmd *cobra.Command, args []string) error {
	httpresponse.InitMeta(cfg.App.Name, "1.0.0", cfg.App.Env)

	// 1. Init Infrastruktur (PostgreSQL)
	db, err := database.InitPostgres(cfg.DB, cfg.Log.Level)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer func() {
		log.Info("closing PostgreSQL connection...")
		if err := sqlDB.Close(); err != nil {
			log.WithError(err).Error("failed to close PostgreSQL connection")
		}
	}()

	// Sementara di Level 1 pakai AutoMigrate (Level 2 diganti SQL migration di cmd/migrate.go)
	if err := db.AutoMigrate(&entity.Customer{}); err != nil {
		return fmt.Errorf("auto migrate customer: %w", err)
	}

	// 2. Manual Constructor DI (dari injection.go)
	customerService := InitCustomerService(db)

	// 3. Setup Gin & HTTP Router
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())

	router := httpController.NewRouter(httpController.RouterDeps{
		CustomerService: customerService,
	})
	router.RegisterRoutes(engine)

	// 4. Start HTTP Server di Goroutine
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.WithField("addr", srv.Addr).Info("starting HTTP server")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 5. Graceful Shutdown (tunggu Ctrl+C / SIGTERM atau server error)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return fmt.Errorf("http server error: %w", err)
	case sig := <-quit:
		log.WithField("signal", sig.String()).Info("shutting down server gracefully...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server forced to shutdown: %w", err)
	}

	log.Info("server exited cleanly")
	return nil
}