package envcfg

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func clearTokenEnv(t *testing.T, env string) {
	t.Helper()
	t.Setenv(TokenEnvVarForEnv(env), "")
	t.Setenv(TokenEnvVar, "")
}

func writeDevConfig(t *testing.T, tokens string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dev.json")
	content := `{"auth":{"tokens":[` + tokens + `]}}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	return path
}

func TestResolveTokenOrder(t *testing.T) {
	configPath := writeDevConfig(t, `"from-config-literal"`)

	t.Run("flag wins over everything", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		t.Setenv(TokenEnvVarForEnv("dev"), "from-per-env")
		t.Setenv(TokenEnvVar, "from-generic")

		resolution, err := resolveToken("dev", "from-flag", configPath, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Token != "from-flag" || resolution.Source != TokenSourceFlag {
			t.Fatalf("unexpected resolution: %+v", resolution)
		}
	})

	t.Run("per-env variable beats the generic variable", func(t *testing.T) {
		clearTokenEnv(t, "prod")
		t.Setenv(TokenEnvVarForEnv("prod"), "from-per-env")
		t.Setenv(TokenEnvVar, "from-generic")

		resolution, err := resolveToken("prod", "", configPath, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Token != "from-per-env" || resolution.Source != "HAZELMERE_API_TOKEN_PROD" {
			t.Fatalf("unexpected resolution: %+v", resolution)
		}
	})

	t.Run("generic variable used when no per-env variable is set", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		t.Setenv(TokenEnvVar, "from-generic")

		resolution, err := resolveToken("dev", "", configPath, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Token != "from-generic" || resolution.Source != TokenEnvVar {
			t.Fatalf("unexpected resolution: %+v", resolution)
		}
	})

	t.Run("literal config token used as a last resort", func(t *testing.T) {
		clearTokenEnv(t, "dev")

		resolution, err := resolveToken("dev", "", configPath, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Token != "from-config-literal" || resolution.Source != TokenSourceConfigFile {
			t.Fatalf("unexpected resolution: %+v", resolution)
		}
	})

	t.Run("unresolved placeholder in config is skipped", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		placeholderConfig := writeDevConfig(t, `"{{SOME_UNSET_PLACEHOLDER_VAR}}"`)

		_, err := resolveToken("dev", "", placeholderConfig, "")
		if err == nil {
			t.Fatal("expected an error when no token source resolves")
		}
	})

	t.Run("no token anywhere returns a clear error", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		emptyConfig := writeDevConfig(t, "")

		resolution, err := resolveToken("dev", "", emptyConfig, "")
		if err == nil {
			t.Fatal("expected an error")
		}
		if resolution.Source != TokenSourceNone {
			t.Fatalf("expected source none, got %q", resolution.Source)
		}
		if !strings.Contains(err.Error(), "HAZELMERE_API_TOKEN_DEV") {
			t.Fatalf("expected the error to mention the per-env variable, got: %v", err)
		}
	})

	t.Run("credentials file used when env vars and flag are absent", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		dir := t.TempDir()
		credPath := filepath.Join(dir, "credentials.json")
		if err := os.WriteFile(credPath, []byte(`{"dev":{"token":"from-credentials"}}`), 0o600); err != nil {
			t.Fatalf("failed to write credentials file: %v", err)
		}

		resolution, err := resolveToken("dev", "", configPath, credPath)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Token != "from-credentials" || resolution.Source != TokenSourceCredential {
			t.Fatalf("unexpected resolution: %+v", resolution)
		}
	})

	t.Run("absent credentials file is not an error", func(t *testing.T) {
		clearTokenEnv(t, "dev")
		dir := t.TempDir()
		missingCredPath := filepath.Join(dir, "does-not-exist.json")

		resolution, err := resolveToken("dev", "", configPath, missingCredPath)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resolution.Source != TokenSourceConfigFile {
			t.Fatalf("expected the config file token as a fallback, got %+v", resolution)
		}
	})
}

func TestReadCredentialsTokenAbsentFileIsNotAnError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.json")

	token, found, warning, err := readCredentialsToken(path, "dev")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("expected not found")
	}
	if warning != "" {
		t.Fatalf("expected no warning, got %q", warning)
	}
	if token != "" {
		t.Fatalf("expected no token, got %q", token)
	}
}

func TestReadCredentialsTokenHonoursWellFormedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	if err := os.WriteFile(path, []byte(`{"prod":{"token":"secret-value"}}`), 0o600); err != nil {
		t.Fatalf("failed to write credentials file: %v", err)
	}

	token, found, warning, err := readCredentialsToken(path, "prod")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found || token != "secret-value" {
		t.Fatalf("expected to find the token, got token=%q found=%v", token, found)
	}
	if warning != "" {
		t.Fatalf("expected no warning, got %q", warning)
	}
}

func TestReadCredentialsTokenMissingEnvEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.json")
	if err := os.WriteFile(path, []byte(`{"prod":{"token":"secret-value"}}`), 0o600); err != nil {
		t.Fatalf("failed to write credentials file: %v", err)
	}

	_, found, _, err := readCredentialsToken(path, "dev")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("expected no token for an env absent from the file")
	}
}

func TestIsPermissive(t *testing.T) {
	tests := []struct {
		name string
		mode os.FileMode
		goos string
		want bool
	}{
		{name: "owner-only on unix is fine", mode: 0o600, goos: "linux", want: false},
		{name: "group readable on unix is permissive", mode: 0o640, goos: "linux", want: true},
		{name: "world readable on unix is permissive", mode: 0o644, goos: "linux", want: true},
		{name: "windows always skips the check", mode: 0o644, goos: "windows", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPermissive(tt.mode, tt.goos); got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestIsPermissiveModeMatchesRuntimeGOOS(t *testing.T) {
	got := isPermissiveMode(0o644)
	want := isPermissive(0o644, runtime.GOOS)
	if got != want {
		t.Fatalf("expected isPermissiveMode to match isPermissive(mode, runtime.GOOS); got %v want %v", got, want)
	}
}
