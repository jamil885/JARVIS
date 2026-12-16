package migrations

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRequiresUpAndDown(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "000001_example.up.sql"), []byte("SELECT 1;"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("expected missing down migration to fail")
	}
}

func TestLoadOrdersAndChecksumsMigrations(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"000002_second.up.sql":   "SELECT 2;",
		"000002_second.down.sql": "SELECT 1;",
		"000001_first.up.sql":    "SELECT 1;",
		"000001_first.down.sql":  "SELECT 0;",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	items, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Version != 1 || items[1].Version != 2 {
		t.Fatalf("unexpected migration order: %#v", items)
	}
	if items[0].Name != "first" || items[1].Name != "second" {
		t.Fatalf("unexpected migration names: %#v", items)
	}
	if items[0].Checksum == "" || items[0].Checksum == items[1].Checksum {
		t.Fatalf("expected distinct non-empty checksums: %#v", items)
	}
}
