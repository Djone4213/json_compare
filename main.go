package main

import (
	"fmt"
	"os"

	"json_compare/compare"
	"json_compare/config"
)

func main() {
	cfg, err := config.Load(config.DefaultEnvPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка загрузки .env: %v\n", err)
		os.Exit(1)
	}

	opts := compare.Options{
		IgnoreKeyOrder:   cfg.IgnoreKeyOrder,
		IgnoreArrayOrder: cfg.IgnoreArrayOrder,
	}

	if cfg.Dir != "" {
		os.Exit(runDirectoryCompare(cfg.Dir, opts))
	}

	if cfg.FileLeft != "" && cfg.FileRight != "" {
		os.Exit(runFileCompare(cfg.FileLeft, cfg.FileRight, opts))
	}

	printUsage()
	os.Exit(2)
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Использование:\n")
	fmt.Fprintf(os.Stderr, "  Настройте параметры в файле .env\n\n")
	fmt.Fprintf(os.Stderr, "  DIR=for_compare           — сравнение папок src/dst\n")
	fmt.Fprintf(os.Stderr, "  FILE_LEFT и FILE_RIGHT    — сравнение двух файлов\n")
	fmt.Fprintf(os.Stderr, "  IGNORE_KEY_ORDER=true     — игнорировать порядок ключей\n")
	fmt.Fprintf(os.Stderr, "  IGNORE_ARRAY_ORDER=true   — игнорировать порядок элементов массива\n")
}

func runDirectoryCompare(baseDir string, opts compare.Options) int {
	results, err := compare.CompareDirectories(baseDir, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ошибка: %v\n", err)
		return 1
	}

	if len(results) == 0 {
		fmt.Printf("В %s\\src нет JSON файлов\n", baseDir)
		return 0
	}

	var identical, different, failed int
	for _, result := range results {
		switch {
		case result.Err != nil:
			failed++
			fmt.Printf("[ошибка] %s: %v\n", result.Name, result.Err)
		case result.Identical():
			identical++
			fmt.Printf("[OK] %s: идентичны\n", result.Name)
		default:
			different++
			fmt.Printf("[DIFF] %s: %d отличий\n", result.Name, len(result.Diffs))
		}
	}

	fmt.Printf("\nИтого: %d файлов, идентичны: %d, с отличиями: %d, с ошибками: %d\n",
		len(results), identical, different, failed)
	fmt.Printf("Результаты сохранены в %s\\result\n", baseDir)

	if different > 0 || failed > 0 {
		return 1
	}
	return 0
}

func runFileCompare(leftPath, rightPath string, opts compare.Options) int {
	diffs, err := compare.CompareFiles(leftPath, rightPath, opts)
	report := compare.FormatReport(leftPath, rightPath, diffs, err)
	fmt.Print(report)

	if err != nil {
		return 1
	}
	if len(diffs) > 0 {
		return 1
	}
	return 0
}
