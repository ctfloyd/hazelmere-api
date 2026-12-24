package clientcfg

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/envcfg"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type Flags struct {
	host       *string
	token      *string
	env        string
	configPath string
}

func Register(flags *flag.FlagSet, env string, configPath string) *Flags {
	return &Flags{
		host:       flags.String("host", "", "Hazelmere API host; defaults to the resolved environment's host or $"+envcfg.HostEnvVar),
		token:      flags.String("token", "", "API token; see 'hazelmere config show' for the resolution order"),
		env:        env,
		configPath: configPath,
	}
}

func (f *Flags) Client() (*client.Hazelmere, error) {
	host, defaulted := envcfg.HostResolution(f.env, *f.host)
	if defaulted && f.env == envcfg.DefaultEnv {
		fmt.Fprintf(os.Stderr, "Targeting %s (%s). Pass --env prod to target production.\n", f.env, host)
	}

	resolution, err := envcfg.ResolveToken(f.env, *f.token, f.configPath)
	if err != nil {
		return nil, err
	}
	for _, warning := range resolution.Warnings {
		fmt.Fprintln(os.Stderr, warning)
	}

	logger := hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError)

	return client.NewHazelmere(
		hz_client.NewHttpClient(hz_client.HttpClientConfig{
			Host:           host,
			TimeoutMs:      30000,
			Retries:        1,
			RetryWaitMs:    250,
			RetryMaxWaitMs: 2000,
		}, func(msg string) { logger.Error(context.Background(), msg) }),
		client.HazelmereConfig{
			Token:              resolution.Token,
			CallingApplication: "hazelmere-cli",
		},
	)
}
