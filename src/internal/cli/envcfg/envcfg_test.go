package envcfg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfigDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}
	return dir
}

func TestAvailableEnvsIn(t *testing.T) {
	dir := writeConfigDir(t, "dev.json", "prod.json", "notes.txt")

	envs, err := AvailableEnvsIn(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"dev", "prod"}
	if len(envs) != len(want) {
		t.Fatalf("expected %v, got %v", want, envs)
	}
	for i := range want {
		if envs[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, envs)
		}
	}
}

func TestValidateEnvInUnknownListsAvailable(t *testing.T) {
	dir := writeConfigDir(t, "dev.json", "prod.json")

	err := ValidateEnvIn("staging", dir)
	if err == nil {
		t.Fatal("expected an error for an unknown environment")
	}
	if !strings.Contains(err.Error(), "dev") || !strings.Contains(err.Error(), "prod") {
		t.Fatalf("expected the error to list available environments, got: %v", err)
	}
}

func TestValidateEnvInKnown(t *testing.T) {
	dir := writeConfigDir(t, "dev.json", "prod.json")

	if err := ValidateEnvIn("prod", dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestConfigPath(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		explicit string
		want     string
	}{
		{name: "default dev resolves to config/dev.json", env: "dev", explicit: "", want: filepath.Join("config", "dev.json")},
		{name: "prod resolves to config/prod.json", env: "prod", explicit: "", want: filepath.Join("config", "prod.json")},
		{name: "explicit path overrides the resolved path", env: "dev", explicit: "custom/path.json", want: "custom/path.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConfigPath(tt.env, tt.explicit); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestHost(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		explicit string
		hostEnv  string
		want     string
	}{
		{name: "prod default", env: "prod", want: "https://api.hazelmere.xyz"},
		{name: "dev default", env: "dev", want: "http://localhost:8080"},
		{name: "explicit host flag overrides everything", env: "prod", explicit: "http://example.com", hostEnv: "http://other.example.com", want: "http://example.com"},
		{name: "HAZELMERE_API_HOST overrides the per-env default", env: "dev", hostEnv: "http://staging.example.com", want: "http://staging.example.com"},
		{name: "unrecognised env without a hardcoded default falls back to DefaultHost", env: "staging", want: DefaultHost},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.hostEnv != "" {
				t.Setenv(HostEnvVar, tt.hostEnv)
			} else {
				t.Setenv(HostEnvVar, "")
			}

			if got := Host(tt.env, tt.explicit); got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestTokenEnvVarForEnv(t *testing.T) {
	if got := TokenEnvVarForEnv("prod"); got != "HAZELMERE_API_TOKEN_PROD" {
		t.Fatalf("expected HAZELMERE_API_TOKEN_PROD, got %q", got)
	}
}

func TestHostResolutionReportsWhenItFellBackToADefault(t *testing.T) {
	t.Setenv(HostEnvVar, "")

	if _, defaulted := HostResolution(DefaultEnv, "https://explicit.example"); defaulted {
		t.Fatal("expected an explicit host not to count as defaulted")
	}

	host, defaulted := HostResolution(DefaultEnv, "")
	if !defaulted {
		t.Fatal("expected the dev default to be reported as defaulted")
	}
	if host != hostDefaults[DefaultEnv] {
		t.Fatalf("expected the dev default host, got %q", host)
	}

	t.Setenv(HostEnvVar, "https://from.env")
	if host, defaulted := HostResolution(DefaultEnv, ""); defaulted || host != "https://from.env" {
		t.Fatalf("expected $%s to win and not count as defaulted, got %q/%v", HostEnvVar, host, defaulted)
	}
}
