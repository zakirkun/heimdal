package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"

	"github.com/heimdal/heimdal/apps/engine-api/internal/config"
)

// Server wraps the HTTP router and dependencies.
type Server struct {
	cfg    *config.Config
	logger zerolog.Logger
	mux    *chi.Mux
}

// New constructs a Server.
func New(cfg *config.Config, logger zerolog.Logger) *Server {
	s := &Server{cfg: cfg, logger: logger, mux: chi.NewMux()}
	s.setupMiddleware()
	s.setupRoutes()
	return s
}

func (s *Server) setupMiddleware() {
	s.mux.Use(middleware.RequestID)
	s.mux.Use(middleware.RealIP)
	s.mux.Use(hlog.NewHandler(s.logger))
	s.mux.Use(hlog.AccessHandler(func(r *http.Request, status, size int, duration time.Duration) {
		hlog.FromRequest(r).Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", status).
			Int("size", size).
			Dur("duration", duration).
			Msg("http.request")
	}))
	s.mux.Use(middleware.Recoverer)
	s.mux.Use(middleware.Timeout(30 * time.Second))
	s.mux.Use(cors.Handler(cors.Options{
		AllowedOrigins:   s.cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
}

func (s *Server) setupRoutes() {
	s.mux.Get("/healthz", s.healthz)
	s.mux.Get("/readyz", s.readyz)
	s.mux.Handle("/metrics", promhttp.Handler())

	s.mux.Route("/v1", func(r chi.Router) {
		r.Get("/version", s.version)

		// Placeholder endpoints for Fase 1 — expanded later.
		r.Get("/alerts", notImplemented)
		r.Get("/alerts/stream", notImplemented)
		r.Get("/events", notImplemented)
		r.Get("/rules", notImplemented)
		r.Get("/mitre/heatmap", notImplemented)
	})
}

func (s *Server) Handler() http.Handler { return s.mux }

// Run starts the HTTP server and blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	srv := &http.Server{
		Addr:              s.cfg.HTTPAddr,
		Handler:           s.mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info().Str("addr", s.cfg.HTTPAddr).Msg("http.listen")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	// TODO: check ClickHouse, Postgres, NATS, Redis readiness.
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) version(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service": s.cfg.ServiceName,
		"version": s.cfg.Version,
		"env":     s.cfg.Env,
	})
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "not implemented"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
