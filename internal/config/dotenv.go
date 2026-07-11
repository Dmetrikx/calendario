package config

import (
	"bufio"
	"os"
	"strings"
)

// loadDotEnv reads KEY=VALUE pairs from a .env file in the current working
// directory, if one exists, and applies them via os.Setenv. Real environment
// variables always win — a var already set (e.g. by the shell, or a Fly
// secret) is never overwritten by .env.
func loadDotEnv() {
	f, err := os.Open(".env")
	if err != nil {
		return // no .env file — nothing to do
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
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
		if key == "" {
			continue
		}
		if _, alreadySet := os.LookupEnv(key); alreadySet {
			continue
		}
		os.Setenv(key, value) //nolint:errcheck
	}
}
