package config

import (
	"os"
	"testing"
)

func TestLoadDotEnv_SetsUnsetVars(t *testing.T) {
	t.Chdir(t.TempDir())
	writeEnvFile(t, ".env", "FOO=bar\n# comment\n\nBAZ=\"quoted value\"\n")
	os.Unsetenv("FOO")
	os.Unsetenv("BAZ")
	defer os.Unsetenv("FOO")
	defer os.Unsetenv("BAZ")

	loadDotEnv()

	if v := os.Getenv("FOO"); v != "bar" {
		t.Errorf("FOO = %q, want %q", v, "bar")
	}
	if v := os.Getenv("BAZ"); v != "quoted value" {
		t.Errorf("BAZ = %q, want %q", v, "quoted value")
	}
}

func TestLoadDotEnv_DoesNotOverrideExistingEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	writeEnvFile(t, ".env", "FOO=from-dotenv\n")
	t.Setenv("FOO", "from-shell")

	loadDotEnv()

	if v := os.Getenv("FOO"); v != "from-shell" {
		t.Errorf("FOO = %q, want %q (shell env should win)", v, "from-shell")
	}
}

func TestLoadDotEnv_NoFileIsNoop(t *testing.T) {
	t.Chdir(t.TempDir())
	loadDotEnv() // should not panic or error when .env is absent
}

func writeEnvFile(t *testing.T, name, contents string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(contents), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}
