package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const DefaultEnvPath = ".env"

// Config holds application settings loaded from .env.
type Config struct {
	Dir              string
	IgnoreKeyOrder   bool
	IgnoreArrayOrder bool
	FileLeft         string
	FileRight        string
}

// Load reads settings from the .env file and environment variables.
// Environment variables override values from the file.
func Load(path string) (Config, error) {
	values, err := readEnvFile(path)
	if err != nil {
		return Config{}, err
	}

	mergeEnv(values)

	cfg := Config{
		Dir:              values["DIR"],
		IgnoreKeyOrder:   parseBool(values["IGNORE_KEY_ORDER"], true),
		IgnoreArrayOrder: parseBool(values["IGNORE_ARRAY_ORDER"], true),
		FileLeft:         values["FILE_LEFT"],
		FileRight:        values["FILE_RIGHT"],
	}

	return cfg, nil
}

func readEnvFile(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}
	defer file.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)

		values[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("чтение %s: %w", path, err)
	}

	return values, nil
}

func mergeEnv(values map[string]string) {
	keys := []string{
		"DIR",
		"IGNORE_KEY_ORDER",
		"IGNORE_ARRAY_ORDER",
		"FILE_LEFT",
		"FILE_RIGHT",
	}

	for _, key := range keys {
		if v, ok := os.LookupEnv(key); ok {
			values[key] = v
		}
	}
}

func parseBool(value string, defaultValue bool) bool {
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}
