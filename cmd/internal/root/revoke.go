package root

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/lego"
	"github.com/go-acme/lego/v5/log"
	"github.com/urfave/cli/v3"
)

func Revoke(ctx context.Context, cmd *cli.Command, cfg *configuration.Configuration) error {
	reason := cmd.Uint(flags.FlgReason)
	keep := cmd.Bool(flags.FlgKeep)

	store := storage.New(cfg.Storage)

	accountNodes := configuration.LookupCertificates(cfg, cmd.StringSlice(flags.FlgCertName))

	var errAccounts error

	for _, accountNode := range accountNodes {
		account, err := store.Account.Get(accountNode.ServerConfig.URL, accountNode.KeyType, accountNode.Email, accountNode.ID)
		if err != nil {
			errAccounts = errors.Join(errAccounts, fmt.Errorf("set up account (%s): %w", accountNode.ID, err))

			continue
		}

		lazyClient := sync.OnceValues(func() (*lego.Client, error) {
			return lego.NewClient(newClientConfig(accountNode.ServerConfig, account, cfg.UserAgent))
		})

		err = handleRegistration(ctx, lazyClient, accountNode.Account, store.Account, account, false)
		if err != nil {
			errAccounts = errors.Join(errAccounts, fmt.Errorf("registration (%s): %w", accountNode.ID, err))

			continue
		}

		client, err := lazyClient()
		if err != nil {
			errAccounts = errors.Join(errAccounts, fmt.Errorf("new client (%s): %w", accountNode.ID, err))

			continue
		}

		var errCertificates error

		for _, cert := range accountNode.Children {
			err = revokeCertificate(ctx, client, store, cert.ID, reason, keep)
			errCertificates = errors.Join(errCertificates, err)

			continue
		}

		errAccounts = errors.Join(errAccounts, errCertificates)
	}

	return errAccounts
}

// TODO(ldez): duplication of `cmd/cmd_certificates_revoke.go`. I need to think about that.
func revokeCertificate(ctx context.Context, client *lego.Client, store *storage.Storage, certID string, reason uint, keep bool) error {
	log.Info("Trying to revoke the certificate.", log.CertNameAttr(certID))

	certBytes, err := store.Certificate.ReadFile(certID, storage.ExtCert)
	if err != nil {
		return fmt.Errorf("certificate reading for domain %s: %w", certID, err)
	}

	err = client.Certificate.RevokeWithReason(ctx, certBytes, &reason)
	if err != nil {
		return fmt.Errorf("certificate revocation for domain %s: %w", certID, err)
	}

	log.Info("The certificate has been revoked.", log.CertNameAttr(certID))

	if keep {
		return nil
	}

	err = store.Archiver.Certificate(certID)
	if err != nil {
		return err
	}

	log.Info("The certificate has been archived.", log.CertNameAttr(certID))

	return nil
}
