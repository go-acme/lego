package root

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-acme/lego/v5/challenge"
	"github.com/go-acme/lego/v5/cmd/internal"
	"github.com/go-acme/lego/v5/cmd/internal/clock"
	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/hook"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/internal/dotenv"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/registration"
)

func Process(ctx context.Context, cfg *configuration.Configuration) error {
	archiver := storage.NewArchiver(cfg.Storage)

	err := archiver.Accounts(cfg)
	if err != nil {
		return err
	}

	err = archiver.Certificates(cfg.Certificates)
	if err != nil {
		return err
	}

	return process(ctx, cfg)
}

func process(ctx context.Context, cfg *configuration.Configuration) error {
	networkStack := getNetworkStack(cfg)

	store := storage.New(cfg.Storage)

	var errAccounts error

	for _, accountNode := range configuration.LookupChallenges(cfg, nil) {
		account, err := store.Account.Get(accountNode.ServerConfig.URL, accountNode.KeyType, accountNode.Email, accountNode.ID)
		if err != nil {
			errAccounts = errors.Join(errAccounts, fmt.Errorf("get account (%s): %w", accountNode.ID, err))

			continue
		}

		lazyClient := sync.OnceValues(func() (*lego.Client, error) {
			return lego.NewClient(newClientConfig(accountNode.ServerConfig, account, cfg.UserAgent))
		})

		err = handleRegistration(ctx, lazyClient, accountNode.Account, store.Account, account, true)
		if err != nil {
			errAccounts = errors.Join(errAccounts, fmt.Errorf("registration (%s): %w", accountNode.ID, err))

			continue
		}

		hm := hook.NewManager(
			store.Certificate,
			withHooks(cfg.Hooks),
			hook.WithAccountMetadata(account),
		)

		var errChallenges error

		for _, chlgNode := range accountNode.Children {
			err := processChallenges(ctx, lazyClient, chlgNode, store, hm, networkStack)
			if err != nil {
				errChallenges = errors.Join(errChallenges, err)

				continue
			}
		}

		errAccounts = errors.Join(errAccounts, errChallenges)
	}

	return errAccounts
}

func processChallenges(ctx context.Context, lazyClient lzSetUp, chlgNode *configuration.ChallengeNode, store *storage.Storage, hm *hook.Manager, networkStack challenge.NetworkStack) error {
	if chlgNode.DNS != nil {
		cleanUp, err := dotenv.Load(chlgNode.DNS.EnvFile)

		defer cleanUp()

		if err != nil {
			return fmt.Errorf("load environment variables: %w", err)
		}
	}

	lazySetup := sync.OnceValues(func() (*lego.Client, error) {
		client, errC := lazyClient()
		if errC != nil {
			return nil, fmt.Errorf("set up client: %w", errC)
		}

		client.Challenge.ResetSolvers()

		errC = setupChallenges(client, chlgNode.Challenge, networkStack)
		if errC != nil {
			return nil, fmt.Errorf("setup challenges: %w", errC)
		}

		return client, nil
	})

	var errCertificates error

	for _, cert := range chlgNode.Certificates {
		// Clone the hook manager for each certificate because:
		// each certificate is different, so the metadata is different, except for the account information.
		hookManager := hm.Clone()

		resource, err := store.Certificate.ReadResource(cert.ID)
		if err != nil {
			_, ok := errors.AsType[*fs.PathError](err)
			if !ok {
				errCertificates = errors.Join(errCertificates, fmt.Errorf("reading certificate resource file for %q: %w", cert.ID, err))

				continue
			}
		}

		if resource == nil {
			// Run
			err = obtain(ctx, lazySetup, cert.ID, cert, store.Certificate, hookManager)
			if err != nil {
				errCertificates = errors.Join(errCertificates, fmt.Errorf("obtain (%s): %w", cert.ID, err))
			}

			continue
		}

		// Renew
		rp := &renewProcessor{
			certConfig:   cert,
			lazyClient:   lazySetup,
			certsStorage: store.Certificate,
			hookManager:  hookManager,
			renewClock:   clock.NewRenewClock(0),
		}

		err = rp.renew(ctx, cert.ID, resource)
		if err != nil {
			errCertificates = errors.Join(errCertificates, fmt.Errorf("renew (%s): %w", cert.ID, err))

			continue
		}
	}

	return errCertificates
}

func getNetworkStack(cfg *configuration.Configuration) challenge.NetworkStack {
	switch cfg.NetworkStack {
	case "ipv4only", "ipv4":
		return challenge.IPv4Only

	case "ipv6only", "ipv6":
		return challenge.IPv6Only

	default:
		return challenge.DualStack
	}
}

func newClientConfig(serverConfig *configuration.Server, account registration.User, ua string) *lego.Config {
	config := lego.NewConfig(account)
	config.CADirURL = serverConfig.URL
	config.UserAgent = ua
	config.Certificate = lego.CertificateConfig{}

	if serverConfig.OverallRequestLimit > 0 {
		config.Certificate.OverallRequestLimit = serverConfig.OverallRequestLimit
	}

	if serverConfig.CertTimeout > 0 {
		config.Certificate.Timeout = time.Duration(serverConfig.CertTimeout) * time.Second
	}

	if serverConfig.HTTPTimeout > 0 {
		config.HTTPClient.Timeout = time.Duration(serverConfig.HTTPTimeout) * time.Second
	}

	if serverConfig.TLSSkipVerify {
		defaultTransport, ok := config.HTTPClient.Transport.(*http.Transport)
		if ok { // This is always true because the default client used by the CLI defined the transport.
			tr := defaultTransport.Clone()
			tr.TLSClientConfig.InsecureSkipVerify = true
			config.HTTPClient.Transport = tr
		}
	}

	config.HTTPClient = internal.NewRetryableClient(config.HTTPClient)

	return config
}

// NOTE(ldez): this is partially a duplication with flags parsing, but the errors are slightly different.
func parseAddress(address string) (string, string, error) {
	if !strings.Contains(address, ":") {
		return "", "", fmt.Errorf("the address only accepts 'interface:port' or ':port' for its argument: '%s'",
			address)
	}

	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", "", fmt.Errorf("could not split address '%s': %w", address, err)
	}

	return host, port, nil
}

func withHooks(hooks *configuration.Hooks) hook.Option {
	if hooks == nil {
		return hook.Noop
	}

	return func(m *hook.Manager) {
		addHook(hooks.Pre, hook.WithPre)(m)
		addHook(hooks.Deploy, hook.WithDeploy)(m)
		addHook(hooks.Post, hook.WithPost)(m)
	}
}

func addHook(h *configuration.Hook, optFn func(cmd string, args []string, timeout time.Duration) hook.Option) hook.Option {
	if h == nil || h.Cmd.IsEmpty() {
		return hook.Noop
	}

	return optFn(h.Cmd.Run, h.Cmd.Arguments, h.Timeout)
}
