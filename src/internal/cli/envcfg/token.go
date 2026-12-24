package envcfg

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
)

const (
	TokenSourceFlag       = "-token flag"
	TokenSourceCredential = "credentials file"
	TokenSourceConfigFile = "config file"
	TokenSourceNone       = "none"
)

type TokenResolution struct {
	Token    string
	Source   string
	Warnings []string
}

func ResolveToken(env string, flagToken string, configPath string) (TokenResolution, error) {
	credentialsPath, err := CredentialsPath()
	if err != nil {
		credentialsPath = ""
	}

	return resolveToken(env, flagToken, configPath, credentialsPath)
}

func CredentialsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".hazelmere", "credentials.json"), nil
}

func resolveToken(env string, flagToken string, configPath string, credentialsPath string) (TokenResolution, error) {
	if flagToken != "" {
		return TokenResolution{Token: flagToken, Source: TokenSourceFlag}, nil
	}

	perEnvVar := TokenEnvVarForEnv(env)
	if value := os.Getenv(perEnvVar); value != "" {
		return TokenResolution{Token: value, Source: perEnvVar}, nil
	}

	if value := os.Getenv(TokenEnvVar); value != "" {
		return TokenResolution{Token: value, Source: TokenEnvVar}, nil
	}

	var warnings []string
	if credentialsPath != "" {
		token, found, warning, err := readCredentialsToken(credentialsPath, env)
		if warning != "" {
			warnings = append(warnings, warning)
		}
		if err == nil && found {
			return TokenResolution{Token: token, Source: TokenSourceCredential, Warnings: warnings}, nil
		}
	}

	if token, ok := configFileToken(configPath); ok {
		return TokenResolution{Token: token, Source: TokenSourceConfigFile, Warnings: warnings}, nil
	}

	return TokenResolution{Source: TokenSourceNone, Warnings: warnings}, fmt.Errorf(
		"an API token is required: pass -token, set $%s or $%s, or add one to %s",
		perEnvVar, TokenEnvVar, credentialsPath,
	)
}

type credentialsEntry struct {
	Token string `json:"token"`
}

func readCredentialsToken(path string, env string) (token string, found bool, warning string, err error) {
	info, statErr := os.Stat(path)
	if statErr != nil {
		if os.IsNotExist(statErr) {
			return "", false, "", nil
		}
		return "", false, "", statErr
	}

	if isPermissiveMode(info.Mode()) {
		return "", false, fmt.Sprintf("warning: %s is readable by more than its owner; ignoring credentials file", path), nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", false, "", err
	}

	var credentials map[string]credentialsEntry
	if err := json.Unmarshal(data, &credentials); err != nil {
		return "", false, "", err
	}

	entry, ok := credentials[env]
	if !ok || entry.Token == "" {
		return "", false, "", nil
	}

	return entry.Token, true, "", nil
}

func isPermissiveMode(mode os.FileMode) bool {
	return isPermissive(mode, runtime.GOOS)
}

func isPermissive(mode os.FileMode, goos string) bool {
	if goos == "windows" {
		return false
	}
	return mode.Perm()&0o077 != 0
}

func configFileToken(path string) (string, bool) {
	if path == "" {
		return "", false
	}

	cfg := hz_config.NewConfigFromPath(path)
	if err := cfg.Read(); err != nil {
		return "", false
	}

	tokens, err := cfg.StringSliceValue("auth.tokens")
	if err != nil || len(tokens) == 0 {
		return "", false
	}

	return tokens[0], true
}
