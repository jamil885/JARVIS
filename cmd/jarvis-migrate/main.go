package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jamil885/JARVIS/internal/migrations"
)

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		fmt.Fprintln(os.Stderr, "usage: jarvis-migrate <up|down>")
		os.Exit(2)
	}
	dsn := os.Getenv("JARVIS_DATABASE_URL")
	if dsn == "" {
		log.Fatal("JARVIS_DATABASE_URL is required")
	}
	dir := os.Getenv("JARVIS_MIGRATIONS_DIR")
	if dir == "" {
		dir = "migrations"
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open PostgreSQL connection: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), migrations.DefaultTimeout())
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}

	runner := migrations.Runner{DB: db, Dir: dir}
	switch os.Args[1] {
	case "up":
		err = runner.Up(ctx)
	case "down":
		err = runner.Down(ctx)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("migrations %s completed\n", os.Args[1])
	_ = time.Second
}
