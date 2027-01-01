package tests

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"calculator-backend/internal/config"
)

func TestParseDotEnv(t *testing.T) {
	input := strings.Join([]string{
		"# comment",
		"",
		"PORT=8080",
		"  SPACED = value with spaces  ",
		`DOUBLE="http://localhost:5173"`,
		"SINGLE='0.1.0'",
		"export EXPORTED=yes",
		"EMPTY=",
		"URL=http://a.com/?x=1#frag",
		`MISMATCHED="abc'`,
	}, "\n")

	got, err := config.ParseDotEnv(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseDotEnv() error = %v", err)
	}

	want := map[string]string{
		"PORT":       "8080",
		"SPACED":     "value with spaces",
		"DOUBLE":     "http://localhost:5173",
		"SINGLE":     "0.1.0",
		"EXPORTED":   "yes",
		"EMPTY":      "",
		"URL":        "http://a.com/?x=1#frag",
		"MISMATCHED": `"abc'`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseDotEnv() = %v, want %v", got, want)
	}
}

func TestParseDotEnvRejectsMalformedLines(t *testing.T) {
	for _, line := range []string{"JUSTAKEY", "=novalue"} {
		t.Run(line, func(t *testing.T) {
			_, err := config.ParseDotEnv(strings.NewReader("OK=1\n" + line))

			if !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatalf("error = %v, want ErrInvalidConfig", err)
			}
			if !strings.Contains(err.Error(), "line 2") {
				t.Errorf("error %q does not mention line 2", err)
			}
		})
	}
}

func TestReadDotEnvUsesFirstExistingFile(t *testing.T) {
	dir := t.TempDir()
	second := writeFile(t, dir, "second.env", "PORT=2")
	third := writeFile(t, dir, "third.env", "PORT=3")

	got, err := config.ReadDotEnv(filepath.Join(dir, "missing.env"), second, third)
	if err != nil {
		t.Fatalf("ReadDotEnv() error = %v", err)
	}
	if got["PORT"] != "2" {
		t.Errorf("PORT = %q, want 2", got["PORT"])
	}
}

func TestReadDotEnvMissingFileIsEmpty(t *testing.T) {
	got, err := config.ReadDotEnv(filepath.Join(t.TempDir(), "missing.env"))

	if err != nil || len(got) != 0 {
		t.Errorf("ReadDotEnv() = %v, %v; want empty map and nil error", got, err)
	}
}

func TestReadDotEnvReportsMalformedFile(t *testing.T) {
	path := writeFile(t, t.TempDir(), ".env", "BROKEN")

	_, err := config.ReadDotEnv(path)

	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Errorf("error = %v, want ErrInvalidConfig", err)
	}
}

func TestFromEnvReadsDotEnvInWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env", "PORT=9191\nCORS_ALLOWED_ORIGINS=http://localhost:5173\nSERVICE_VERSION=0.1.0\n")
	t.Chdir(dir)
	clearEnv(t, "PORT", "CORS_ALLOWED_ORIGINS", "SERVICE_VERSION")

	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}

	if cfg.Port != 9191 || cfg.ServiceVersion != "0.1.0" ||
		!reflect.DeepEqual(cfg.CORSAllowedOrigins, []string{"http://localhost:5173"}) {
		t.Errorf("FromEnv() = %+v, want values from .env", cfg)
	}
}

func TestFromEnvReadsDotEnvFromParentDirectory(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".env", "PORT=9292")
	child := filepath.Join(root, "backend")
	if err := os.Mkdir(child, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	clearEnv(t, "PORT")

	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}
	if cfg.Port != 9292 {
		t.Errorf("Port = %d, want 9292", cfg.Port)
	}
}

func TestFromEnvPrefersRealEnvironmentOverDotEnv(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env", "PORT=9191\nSERVICE_VERSION=from-file")
	t.Chdir(dir)
	t.Setenv("PORT", "9393")
	clearEnv(t, "SERVICE_VERSION")

	cfg, err := config.FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}

	if cfg.Port != 9393 {
		t.Errorf("Port = %d, want 9393 from the environment", cfg.Port)
	}
	if cfg.ServiceVersion != "from-file" {
		t.Errorf("ServiceVersion = %q, want from-file", cfg.ServiceVersion)
	}
}

func TestFromEnvValidatesDotEnvValues(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env", "PORT=abc")
	t.Chdir(dir)
	clearEnv(t, "PORT")

	_, err := config.FromEnv()

	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Errorf("FromEnv() error = %v, want ErrInvalidConfig", err)
	}
}

func TestFromEnvFailsOnMalformedDotEnv(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".env", "BROKEN")
	t.Chdir(dir)

	_, err := config.FromEnv()

	if !errors.Is(err, config.ErrInvalidConfig) {
		t.Errorf("FromEnv() error = %v, want ErrInvalidConfig", err)
	}
}

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// clearEnv makes the variables empty for this test, which config treats as unset.
func clearEnv(t *testing.T, keys ...string) {
	t.Helper()
	for _, key := range keys {
		t.Setenv(key, "")
	}
}
