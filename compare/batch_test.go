package compare

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareDirectories(t *testing.T) {
	baseDir := t.TempDir()
	srcDir := filepath.Join(baseDir, "src")
	dstDir := filepath.Join(baseDir, "dst")
	resultDir := filepath.Join(baseDir, "result")

	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := writeFile(filepath.Join(srcDir, "same.json"), []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dstDir, "same.json"), []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(srcDir, "diff.json"), []byte(`{"a":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dstDir, "diff.json"), []byte(`{"a":2}`)); err != nil {
		t.Fatal(err)
	}

	results, err := CompareDirectories(baseDir, Options{
		IgnoreKeyOrder:   true,
		IgnoreArrayOrder: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	sameReport, err := readFile(filepath.Join(resultDir, "same.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sameReport), "JSON файлы идентичны") {
		t.Fatalf("unexpected same report: %s", sameReport)
	}

	diffReport, err := readFile(filepath.Join(resultDir, "diff.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(diffReport), "Найдено отличий: 1") {
		t.Fatalf("unexpected diff report: %s", diffReport)
	}
}
