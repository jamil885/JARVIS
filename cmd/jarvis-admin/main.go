package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jamil885/JARVIS/internal/httpapi"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "create-user" {
		log.Fatal("usage: JARVIS_DATABASE_URL=... JARVIS_ADMIN_USERNAME=... JARVIS_ADMIN_PASSWORD=... go run ./cmd/jarvis-admin create-user")
	}
	databaseURL := os.Getenv("JARVIS_DATABASE_URL")
	username := strings.TrimSpace(os.Getenv("JARVIS_ADMIN_USERNAME"))
	password := os.Getenv("JARVIS_ADMIN_PASSWORD")
	if databaseURL == "" || username == "" || password == "" {
		log.Fatal("JARVIS_DATABASE_URL, JARVIS_ADMIN_USERNAME and JARVIS_ADMIN_PASSWORD are required")
	}
	if len(username) > 80 {
		log.Fatal("username must be 80 characters or fewer")
	}
	hash, err := httpapi.HashPasswordForBootstrap(password)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal("database connection failed")
	}
	defer pool.Close()
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatal("database transaction failed")
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "LOCK TABLE users IN EXCLUSIVE MODE"); err != nil {
		log.Fatal("could not lock users table")
	}
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&count); err != nil {
		log.Fatal("could not inspect users table")
	}
	if count != 0 {
		log.Fatal("bootstrap is disabled because a user already exists; use a reviewed account recovery procedure")
	}
	id, err := newUUID()
	if err != nil {
		log.Fatal("could not generate user ID")
	}
	if _, err := tx.Exec(ctx, "INSERT INTO users (id, username, password_hash) VALUES ($1, $2, $3)", id, username, hash); err != nil {
		log.Fatal("could not create owner account")
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatal("could not commit owner account")
	}
	fmt.Println("Owner account created:", username)
}

func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
