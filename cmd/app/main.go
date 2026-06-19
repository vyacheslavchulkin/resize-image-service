package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dgraph-io/ristretto/v2"
	"github.com/vyacheslavchulkin/resize-image-service/internal/config"
	"github.com/vyacheslavchulkin/resize-image-service/internal/handler"
	"github.com/vyacheslavchulkin/resize-image-service/internal/middleware"
	"github.com/vyacheslavchulkin/resize-image-service/internal/model"
	"github.com/vyacheslavchulkin/resize-image-service/internal/repository"
	"github.com/vyacheslavchulkin/resize-image-service/internal/service"
)

func main() {
	cfg := config.Load()

	cache, err := ristretto.NewCache(&ristretto.Config[string, *model.Image]{
		Cost: func(value *model.Image) int64 {
			if value == nil {
				return 1
			}
			return value.Size
		},
		NumCounters: 1e7,
		MaxCost:     int64(cfg.CacheSizeMB) * 1024 * 1024,
		BufferItems: 64,
	})
	if err != nil {
		panic(err)
	}
	defer cache.Close()

	repo, err := repository.NewFileStore(cfg.StorageDir)
	if err != nil {
		log.Fatalf("Failed to initialize file storage: %v", err)
	}

	svc := service.NewResizeService(cache, repo)
	router := middleware.Logger(handler.NewRouter(cfg, handler.NewResizeHandler(cfg, svc), repo))

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting | port=%s | storage=%s", cfg.Port, cfg.StorageDir)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Create a deadline to wait for.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
