package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/envcfg"
)

func RunShow(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("config show", flag.ContinueOnError)
	host := flags.String("host", "", "override the resolved API host")
	token := flags.String("token", "", "override the resolved API token")
	if err := flags.Parse(args); err != nil {
		return err
	}

	resolvedHost := envcfg.Host(env, *host)
	resolution, tokenErr := envcfg.ResolveToken(env, *token, configPath)
	for _, warning := range resolution.Warnings {
		fmt.Fprintln(os.Stderr, warning)
	}

	fmt.Printf("Environment:  %s\n", env)
	fmt.Printf("Config path:  %s (%s)\n", configPath, existence(configPath))
	fmt.Printf("API host:     %s\n", resolvedHost)

	if tokenErr != nil {
		fmt.Printf("API token:    not set\n")
		fmt.Printf("Token source: none (%v)\n", tokenErr)
		return nil
	}

	fmt.Printf("API token:    %s\n", maskToken(resolution.Token))
	fmt.Printf("Token source: %s\n", resolution.Source)
	return nil
}

func existence(path string) string {
	if _, err := os.Stat(path); err != nil {
		return "missing"
	}
	return "exists"
}

func maskToken(token string) string {
	if token == "" {
		return "not set"
	}
	if len(token) <= 8 {
		return fmt.Sprintf("set (%d chars)", len(token))
	}
	return fmt.Sprintf("%s... (%d chars)", token[:4], len(token))
}
