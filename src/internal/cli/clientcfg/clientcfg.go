package clientcfg

import (
	"context"
	"errors"
	"flag"
	"os"

	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_client"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

const DefaultHost = "https://api.hazelmere.xyz"

const HostEnvVar = "HAZELMERE_API_HOST"

const TokenEnvVar = "HAZELMERE_API_TOKEN"

type Flags struct {
	host  *string
	token *string
}

func Register(flags *flag.FlagSet) *Flags {
	return &Flags{
		host:  flags.String("host", "", "Hazelmere API host; defaults to $"+HostEnvVar+" or "+DefaultHost),
		token: flags.String("token", "", "API token; defaults to $"+TokenEnvVar),
	}
}

func (f *Flags) Client() (*client.Hazelmere, error) {
	host := *f.host
	if host == "" {
		host = envOr(HostEnvVar, DefaultHost)
	}

	token := *f.token
	if token == "" {
		token = os.Getenv(TokenEnvVar)
	}
	if token == "" {
		return nil, errors.New("an API token is required: pass -token or set $" + TokenEnvVar)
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
			Token:              token,
			CallingApplication: "hazelmere-cli",
		},
	)
}

func envOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}
