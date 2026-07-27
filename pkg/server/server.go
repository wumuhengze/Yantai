// Package server provides an HTTP server lifecycle manager for the Yantai
// framework, including graceful shutdown and signal handling.
//
// This is a Tier 1 package 鈥?it depends on config and log but must not import
// middleware, response, errors, validate, db, cache, auth, or crud.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/wumuhengze/Yantai/pkg/config"
	"github.com/wumuhengze/Yantai/pkg/log"
)

// Server wraps an *http.Server with lifecycle management (start, graceful
// shutdown, OS signal handling) and exposes its configuration.
type Server struct {
	httpServer *http.Server
	cfg        config.ServerConfig
}

// New creates a Server bound to handler and cfg. It converts cfg timeouts
// (seconds) to time.Duration and logs the target address.
func New(handler http.Handler, cfg config.ServerConfig) *Server {
	s := &Server{
		cfg: cfg,
		httpServer: &http.Server{
			Addr:           fmt.Sprintf(":%d", cfg.Port),
			Handler:        handler,
			ReadTimeout:    time.Duration(cfg.ReadTimeout) * time.Second,
			WriteTimeout:   time.Duration(cfg.WriteTimeout) * time.Second,
			MaxHeaderBytes: cfg.MaxHeaderBytes,
		},
	}
	log.Infof("server listening on :%d", s.cfg.Port)
	return s
}

// Run starts the HTTP server and blocks until a shutdown signal
// (SIGINT, SIGTERM) is received or the server encounters a fatal error
// (not http.ErrServerClosed).
//
// On receiving a signal it initiates a graceful shutdown with the
// configured ShutdownTimeout and logs lifecycle events via the log package.
func (s *Server) Run() error {
	// Start the server in a goroutine.
	go func() {
		log.Infof("server listening on :%d", s.cfg.Port)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	// Wait for an interrupt / termination signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("server shutting down...")

	// Graceful shutdown with timeout.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(s.cfg.ShutdownTimeout)*time.Second,
	)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", zap.Error(err))
		return err
	}

	log.Info("server stopped")
	return nil
}

// Shutdown gracefully shuts down the underlying HTTP server. The caller
// controls the deadline via ctx. This method is provided for advanced use
// cases where the caller wants to integrate with its own orchestration
// (e.g. within a pre-existing signal handler).
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// HealthHandler returns a simple http.HandlerFunc that responds with
// HTTP 200 OK and a JSON body {"status":"ok"}.
//
// Users can mount it at /health, /ready, or any other liveness /
// readiness endpoint:
//
//	router.GET("/health", gin.WrapH(server.HealthHandler()))
//	mux.Handle("GET /health", server.HealthHandler())
func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}
