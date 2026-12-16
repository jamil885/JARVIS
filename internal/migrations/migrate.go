package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const advisoryLockID int64 = 0x4a41525649534d47

var migrationName = regexp.MustCompile(`^([0-9]{6})_([a-z0-9_]+)\.(up|down)\.sql$`)

type Migration struct {
	Version  int64
	Name     string
	UpPath   string
	DownPath  string
	UpSQL    []byte
	DownSQL  []byte
	Checksum string
}

type Runner struct {
	DB  *sql.DB
	Dir string
}

func Load(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}
	byVersion := make(map[int64]*Migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		m := migrationName.FindStringSubmatch(entry.Name())
		if m == nil {
			continue
		}
		version, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse migration version %q: %w", entry.Name(), err)
		}
		item := byVersion[version]
		if item == nil {
			item = &Migration{Version: version, Name: m[2]}
			byVersion[version] = item
		}
		if item.Name != m[2] {
			return nil, fmt.Errorf("migration version %06d has conflicting names", version)
		}
		path := filepath.Join(dir, entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		switch m[3] {
		case "up":
			if item.UpPath != "" {
				return nil, fmt.Errorf("duplicate up migration for version %06d", version)
			}
			item.UpPath, item.UpSQL = path, content
		case "down":
			if item.DownPath != "" {
				return nil, fmt.Errorf("duplicate down migration for version %06d", version)
			}
			item.DownPath, item.DownSQL = path, content
		}
	}
	result := make([]Migration, 0, len(byVersion))
	for _, item := range byVersion {
		if item.UpPath == "" || item.DownPath == "" {
			return nil, fmt.Errorf("migration %06d_%s must have both up and down files", item.Version, item.Name)
		}
		sum := sha256.Sum256(item.UpSQL)
		item.Checksum = hex.EncodeToString(sum[:])
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Version < result[j].Version })
	for i := 1; i < len(result); i++ {
		if result[i-1].Version == result[i].Version {
			return nil, fmt.Errorf("duplicate migration version %06d", result[i].Version)
		}
	}
	return result, nil
}

func (r Runner) Up(ctx context.Context) error {
	if r.DB == nil {
		return errors.New("migration database is nil")
	}
	items, err := Load(r.Dir)
	if err != nil {
		return err
	}
	if _, err := r.DB.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	for _, item := range items {
		if err := r.applyUp(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

func (r Runner) applyUp(ctx context.Context, item Migration) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %06d: %w", item.Version, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", advisoryLockID); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	var existing string
	err = tx.QueryRowContext(ctx, "SELECT checksum FROM schema_migrations WHERE version = $1", item.Version).Scan(&existing)
	if err == nil {
		if existing != item.Checksum {
			return fmt.Errorf("migration %06d checksum mismatch: applied=%s current=%s; do not edit applied migrations", item.Version, existing, item.Checksum)
		}
		return tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("read migration version %06d: %w", item.Version, err)
	}
	if _, err := tx.ExecContext(ctx, string(item.UpSQL)); err != nil {
		return fmt.Errorf("apply migration %06d_%s: %w", item.Version, item.Name, err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations(version, name, checksum) VALUES ($1, $2, $3)",
		item.Version, item.Name, item.Checksum); err != nil {
		return fmt.Errorf("record migration %06d: %w", item.Version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %06d: %w", item.Version, err)
	}
	return nil
}

func (r Runner) Down(ctx context.Context) error {
	if r.DB == nil {
		return errors.New("migration database is nil")
	}
	items, err := Load(r.Dir)
	if err != nil {
		return err
	}
	if _, err := r.DB.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version BIGINT PRIMARY KEY,
			name TEXT NOT NULL,
			checksum TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin rollback: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", advisoryLockID); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	var version int64
	var checksum string
	err = tx.QueryRowContext(ctx, "SELECT version, checksum FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&version, &checksum)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("no applied migration to roll back")
	}
	if err != nil {
		return fmt.Errorf("read latest migration: %w", err)
	}
	var selected *Migration
	for i := range items {
		if items[i].Version == version {
			selected = &items[i]
			break
		}
	}
	if selected == nil {
		return fmt.Errorf("applied migration %06d has no matching local files", version)
	}
	if checksum != selected.Checksum {
		return fmt.Errorf("migration %06d checksum mismatch; refusing rollback with changed source", version)
	}
	if _, err := tx.ExecContext(ctx, string(selected.DownSQL)); err != nil {
		return fmt.Errorf("roll back migration %06d_%s: %w", version, selected.Name, err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM schema_migrations WHERE version = $1", version); err != nil {
		return fmt.Errorf("remove migration record %06d: %w", version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit rollback %06d: %w", version, err)
	}
	return nil
}

func (m Migration) String() string {
	return fmt.Sprintf("%06d_%s", m.Version, strings.TrimSpace(m.Name))
}

func DefaultTimeout() time.Duration { return 30 * time.Second }
