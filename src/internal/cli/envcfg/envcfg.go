package envcfg

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const DefaultEnv = "dev"

const ConfigDir = "config"

const HostEnvVar = "HAZELMERE_API_HOST"

const TokenEnvVar = "HAZELMERE_API_TOKEN"

const DefaultHost = "https://api.hazelmere.xyz"

var hostDefaults = map[string]string{
	"prod": "https://api.hazelmere.xyz",
	"dev":  "http://localhost:8080",
}

func AvailableEnvs() ([]string, error) {
	return AvailableEnvsIn(ConfigDir)
}

func AvailableEnvsIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", dir, err)
	}

	var envs []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		envs = append(envs, strings.TrimSuffix(name, ".json"))
	}

	sort.Strings(envs)
	return envs, nil
}

func ValidateEnv(env string) error {
	return ValidateEnvIn(env, ConfigDir)
}

func ValidateEnvIn(env string, dir string) error {
	envs, err := AvailableEnvsIn(dir)
	if err != nil {
		return err
	}

	if slices.Contains(envs, env) {
		return nil
	}

	return fmt.Errorf("unknown environment %q; available environments: %s", env, strings.Join(envs, ", "))
}

func ConfigPath(env string, explicit string) string {
	if explicit != "" {
		return explicit
	}
	return filepath.Join(ConfigDir, env+".json")
}

func Host(env string, explicit string) string {
	host, _ := HostResolution(env, explicit)
	return host
}

func HostResolution(env string, explicit string) (string, bool) {
	if explicit != "" {
		return explicit, false
	}

	if value := os.Getenv(HostEnvVar); value != "" {
		return value, false
	}

	if host, ok := hostDefaults[env]; ok {
		return host, true
	}

	return DefaultHost, true
}

func TokenEnvVarForEnv(env string) string {
	return TokenEnvVar + "_" + strings.ToUpper(env)
}
