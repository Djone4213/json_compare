package compare

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileResult describes comparison of one file pair.
type FileResult struct {
	Name      string
	LeftPath  string
	RightPath string
	Diffs     []Diff
	Err       error
}

func (r FileResult) Identical() bool {
	return r.Err == nil && len(r.Diffs) == 0
}

// CompareDirectories compares JSON files from src and dst subfolders
// and writes reports into the result subfolder using the same filenames.
func CompareDirectories(baseDir string, opts Options) ([]FileResult, error) {
	srcDir := filepath.Join(baseDir, "src")
	dstDir := filepath.Join(baseDir, "dst")
	resultDir := filepath.Join(baseDir, "result")

	if err := ensureDir(srcDir); err != nil {
		return nil, fmt.Errorf("src: %w", err)
	}
	if err := ensureDir(dstDir); err != nil {
		return nil, fmt.Errorf("dst: %w", err)
	}
	if err := os.MkdirAll(resultDir, 0o755); err != nil {
		return nil, fmt.Errorf("result: %w", err)
	}

	srcFiles, err := listJSONFiles(srcDir)
	if err != nil {
		return nil, err
	}

	results := make([]FileResult, 0, len(srcFiles))
	for _, name := range srcFiles {
		leftPath := filepath.Join(srcDir, name)
		rightPath := filepath.Join(dstDir, name)
		outPath := filepath.Join(resultDir, name)

		result := FileResult{
			Name:      name,
			LeftPath:  leftPath,
			RightPath: rightPath,
		}

		if _, err := os.Stat(rightPath); err != nil {
			result.Err = fmt.Errorf("файл отсутствует в dst: %s", name)
		} else {
			result.Diffs, result.Err = CompareFiles(leftPath, rightPath, opts)
		}

		report := FormatReport(leftPath, rightPath, result.Diffs, result.Err)
		if err := writeFile(outPath, []byte(report)); err != nil {
			return results, fmt.Errorf("запись %s: %w", outPath, err)
		}

		results = append(results, result)
	}

	return results, nil
}

func listJSONFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".json") {
			names = append(names, entry.Name())
		}
	}

	sort.Strings(names)
	return names, nil
}

func ensureDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s не является папкой", path)
	}
	return nil
}
