package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jamil885/JARVIS/internal/httpapi"
)

func main() {
	addr := os.Getenv("JARVIS_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewHandler(databaseReadiness),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("jarvis core listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}

func databaseReadiness() error {
	databaseURL := os.Getenv("JARVIS_DATABASE_URL")
	if databaseURL == "" {
		return errors.New("JARVIS_DATABASE_URL is not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return errors.New("database connection unavailable")
	}
	defer conn.Close(context.Background())

	if err := conn.Ping(ctx); err != nil {
		return errors.New("database ping failed")
	}
	return nil
}
