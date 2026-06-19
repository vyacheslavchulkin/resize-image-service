package handler

import (
	"net/http"

	"github.com/vyacheslavchulkin/resize-image-service/internal/config"
)

type ResizeHandlerInterface interface {
	Get(w http.ResponseWriter, r *http.Request)
}

type HealthChecker interface {
	IsHealthy() bool
}

func NewRouter(cfg *config.Config, resizeHandler ResizeHandlerInterface, healthChecker ...HealthChecker) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		// Check all health checkers if provided
		for _, checker := range healthChecker {
			if !checker.IsHealthy() {
				w.WriteHeader(http.StatusServiceUnavailable)
				w.Write([]byte("service unhealthy"))
				return
			}
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("User-agent: * \nDisallow: / "))
	})

	mux.Handle("GET /files/",
		http.StripPrefix("/files/", http.FileServer(http.Dir(cfg.StorageDir))),
	)

	mux.HandleFunc("GET /i/{size}/{file_path...}", resizeHandler.Get)

	return mux
}
