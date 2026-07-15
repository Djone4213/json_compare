package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")

	content := `DIR=for_compare
IGNORE_KEY_ORDER=false
IGNORE_ARRAY_ORDER=true
FILE_LEFT=a.json
FILE_RIGHT=b.json
`
	if err := os.WriteFile(envPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Dir != "for_compare" {
		t.Fatalf("unexpected dir: %s", cfg.Dir)
	}
	if cfg.IgnoreKeyOrder {
		t.Fatal("expected ignore key order false")
	}
	if !cfg.IgnoreArrayOrder {
		t.Fatal("expected ignore array order true")
	}
	if cfg.FileLeft != "a.json" || cfg.FileRight != "b.json" {
		t.Fatalf("unexpected files: %s %s", cfg.FileLeft, cfg.FileRight)
	}
}
