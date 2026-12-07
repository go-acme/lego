package pdns

import (
	"net/http"
	"net/url"
	"time"

	"github.com/go-acme/lego/v5/challenge/dns01"
	"github.com/go-acme/lego/v5/platform/env"
)

// Config is used to configure the creation of the DNSProvider.
type Config struct {
	Host       *url.URL
	APIKey     string
	ServerName string
	APIVersion int

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
	HTTPClient         *http.Client
}

// NewDefaultConfig returns a default configuration for the DNSProvider.
func NewDefaultConfig() *Config {
	return &Config{
		ServerName:         env.GetOrDefaultString(EnvServerName, "localhost"),
		APIVersion:         env.GetOrDefaultInt(EnvAPIVersion, 0),
		TTL:                env.GetOrDefaultInt(EnvTTL, dns01.DefaultTTL),
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, 120*time.Second),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, 2*time.Second),
		HTTPClient: &http.Client{
			Timeout: env.GetOrDefaultSecond(EnvHTTPTimeout, 30*time.Second),
		},
	}
}

type serverConfig struct {
	Host       *url.URL
	APIKey     string
	ServerName string
	APIVersion int

	HTTPClient *http.Client
}

func newDefaultServerConfig() *serverConfig {
	return &serverConfig{
		ServerName: env.GetOrDefaultString(EnvServerName, "localhost"),
		APIVersion: env.GetOrDefaultInt(EnvAPIVersion, 0),
		HTTPClient: &http.Client{
			Timeout: env.GetOrDefaultSecond(EnvHTTPTimeout, 30*time.Second),
		},
	}
}

type multiConfig struct {
	ServerConfigs map[string]*serverConfig

	PropagationTimeout time.Duration
	PollingInterval    time.Duration
	TTL                int
}

func newDefaultMultiConfig() *multiConfig {
	return &multiConfig{
		ServerConfigs:      make(map[string]*serverConfig),
		TTL:                env.GetOrDefaultInt(EnvTTL, dns01.DefaultTTL),
		PropagationTimeout: env.GetOrDefaultSecond(EnvPropagationTimeout, 120*time.Second),
		PollingInterval:    env.GetOrDefaultSecond(EnvPollingInterval, 2*time.Second),
	}
}
