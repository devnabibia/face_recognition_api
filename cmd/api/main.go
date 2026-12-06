package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/devnabibia/face_recognition_api/internal/config"
	"github.com/devnabibia/face_recognition_api/internal/database"
	"github.com/devnabibia/face_recognition_api/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)


func connectDatabase(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		pool, err := database.Connect(ctx, databaseURL)
		if err == nil {
			return pool, nil
		}
		lastErr = err
		if attempt == 3 {
			break
		}
		delay := time.Duration(attempt) * time.Second
		log.Printf("database connection attempt %d/3 failed: %v; retrying in %s", attempt, err, delay)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, fmt.Errorf("database connection failed after 3 attempts: %w", lastErr)
}

func main() {
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := connectDatabase(ctx, cfg.DatabaseURL)
	if err != nil { log.Fatalf("database connection: %v", err) }
	defer pool.Close()

	handler := httpapi.New(cfg, pool)
	server := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5*time.Second, ReadTimeout: 15*time.Second, WriteTimeout: 30*time.Second, IdleTimeout: 60*time.Second}
	go func() {
		log.Printf("SmartBrain API listening on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed { log.Fatalf("server: %v", err) }
	}()
	<-ctx.Done()
	shutdownCtx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	if err := server.Shutdown(shutdownCtx); err != nil { log.Printf("graceful shutdown: %v", err); os.Exit(1) }
}
