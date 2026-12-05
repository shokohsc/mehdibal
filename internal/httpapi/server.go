// Package httpapi exposes the station catalog over HTTP and serves the Vue app.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"gasmeup-fr/internal/station"
)

// Options configures the HTTP handler.
type Options struct {
	WebDir         string
	AllowedOrigins []string
	RequestTimeout time.Duration
}

// Server holds HTTP dependencies.
type Server struct {
	store          *station.Store
	logger         *slog.Logger
	webDir         string
	allowedOrigins map[string]struct{}
	allowAllOrigin bool
	requestTimeout time.Duration
}

// NewHandler builds the complete HTTP handler, including middleware.
func NewHandler(store *station.Store, logger *slog.Logger, opts Options) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	if opts.RequestTimeout <= 0 {
		opts.RequestTimeout = 20 * time.Second
	}

	s := &Server{
		store:          store,
		logger:         logger,
		webDir:         opts.WebDir,
		allowedOrigins: make(map[string]struct{}, len(opts.AllowedOrigins)),
		requestTimeout: opts.RequestTimeout,
	}
	for _, origin := range opts.AllowedOrigins {
		if origin == "*" {
			s.allowAllOrigin = true
			continue
		}
		s.allowedOrigins[origin] = struct{}{}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /api/v1/fuels", s.handleFuels)
	mux.HandleFunc("GET /api/v1/meta", s.handleMeta)
	mux.HandleFunc("GET /api/v1/stations", s.handleSearch)
	mux.HandleFunc("GET /api/v1/stations/{id}", s.handleStation)
	mux.Handle("GET /", spaHandler(s.webDir))

	return s.recoverer(s.withLogging(s.withSecurityHeaders(s.withCORS(s.withTimeout(mux)))))
}
