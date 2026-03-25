package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/kolbeypruitt/prop-walk-processor/internal/config"
	"github.com/kolbeypruitt/prop-walk-processor/internal/db"
	"github.com/kolbeypruitt/prop-walk-processor/internal/handler"
	"github.com/kolbeypruitt/prop-walk-processor/internal/processor"
	"github.com/kolbeypruitt/prop-walk-processor/internal/storage"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	// Set up structured logging
	logLevel := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Initialize dependencies
	database, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer database.Close()

	store := storage.New(cfg.SupabaseURL, cfg.SupabaseServiceKey)
	pipeline := processor.NewPipeline(database, store, cfg.WebPQuality, cfg.ThumbnailWidth, cfg.ThumbnailQuality)

	slog.Info("prop-walk-processor starting",
		"workers", cfg.WorkerCount,
		"poll_interval", cfg.PollInterval,
		"port", cfg.Port,
	)

	// Webhook job channel (for future use)
	webhookCh := make(chan handler.WebhookPayload, 100)

	// Start worker pool
	var wg sync.WaitGroup
	jobCh := make(chan db.PhotoJob, cfg.WorkerCount*2)

	for i := range cfg.WorkerCount {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			worker(ctx, workerID, jobCh, pipeline)
		}(i)
	}

	// Start poller
	go poller(ctx, database, jobCh, webhookCh, cfg.PollInterval, cfg.WorkerCount)

	// Start HTTP server (health check + webhook endpoint)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	mux.Handle("POST /webhook/photo", handler.NewWebhookHandler(cfg.WebhookSecret, webhookCh))

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	go func() {
		slog.Info("http server listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "err", err)
		}
	}()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	slog.Info("shutting down...")
	cancel()

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	srv.Shutdown(shutdownCtx)

	// Wait for workers to finish current jobs
	close(jobCh)
	wg.Wait()

	slog.Info("shutdown complete")
}

// worker processes photos from the job channel.
func worker(ctx context.Context, id int, jobs <-chan db.PhotoJob, pipeline *processor.Pipeline) {
	slog.Info("worker started", "worker_id", id)
	for job := range jobs {
		if ctx.Err() != nil {
			return
		}
		if err := pipeline.Process(ctx, job); err != nil {
			slog.Error("processing failed", "worker_id", id, "photo_id", job.ID, "err", err)
		}
	}
}

// poller periodically checks for pending photos and sends them to the job channel.
// It also forwards webhook-triggered jobs.
func poller(ctx context.Context, database *db.DB, jobCh chan<- db.PhotoJob, webhookCh <-chan handler.WebhookPayload, interval time.Duration, batchSize int) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			jobs, err := database.FetchPending(ctx, batchSize)
			if err != nil {
				slog.Error("poll failed", "err", err)
				continue
			}
			for _, job := range jobs {
				select {
				case jobCh <- job:
				case <-ctx.Done():
					return
				}
			}
			if len(jobs) > 0 {
				slog.Info("polled pending photos", "count", len(jobs))
			}

		case wp := <-webhookCh:
			// Convert webhook payload to job (already marked as processing by webhook trigger)
			jobCh <- db.PhotoJob{
				ID:          wp.PhotoID,
				PropertyID:  wp.PropertyID,
				StoragePath: wp.StoragePath,
				RoomKey:     wp.RoomKey,
			}
		}
	}
}
