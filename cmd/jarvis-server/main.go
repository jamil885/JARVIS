package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jamil885/JARVIS/internal/httpapi"
)

func main() {
	databaseURL := os.Getenv("JARVIS_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("JARVIS_DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		cancel()
		log.Fatal("could not configure PostgreSQL pool")
	}
	if err := pool.Ping(ctx); err != nil {
		cancel()
		pool.Close()
		log.Fatal("PostgreSQL is unavailable")
	}
	cancel()
	defer pool.Close()

	addr := os.Getenv("JARVIS_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewCoreHandler(pool, httpapi.MockProvider{}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Printf("jarvis core listening on %s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := server.Shutdown(shutdown); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
