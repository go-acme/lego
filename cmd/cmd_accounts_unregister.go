package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/prompt"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/log"
	"github.com/urfave/cli/v3"
)

func createAccountUnregister() *cli.Command {
	return &cli.Command{
		Name:   "unregister",
		Usage:  "Deactivate/unregister an account and archive its files.",
		Action: accountUnregister,
		Flags:  flags.CreateUnregisterFlags(),
	}
}

func accountUnregister(ctx context.Context, cmd *cli.Command) error {
	log.Info("Unregistering account.",
		slog.String("account", storage.GetEffectiveAccountID(cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))),
		slog.String("email", cmd.String(flags.FlgEmail)),
		slog.String("server", cmd.String(flags.FlgServer)),
	)

	if !prompt.Confirm("Do you want to proceed?") {
		log.Info("Aborting.")
		return nil
	}

	basePath := cmd.String(flags.FlgPath)

	accountsStorage := storage.NewAccountsStorage(basePath)

	account, err := findAccountByID(accountsStorage, cmd)
	if err != nil {
		return err
	}

	if account.Registration == nil {
		return fmt.Errorf("the account %s is not registered", account.GetID())
	}

	client, err := newClient(cmd, account)
	if err != nil {
		return fmt.Errorf("set up client: %w", err)
	}

	err = client.Registration.DeleteRegistration(ctx)
	if err != nil {
		return fmt.Errorf("could not deactivate the account: %w", err)
	}

	archiver := storage.NewArchiver(basePath)

	err = archiver.Account(account)
	if err != nil {
		return errors.Join(errors.New("the account has been deactivated but its files have not been archived"), err)
	}

	return nil
}

func findAccountByID(accountsStorage *storage.AccountsStorage, cmd *cli.Command) (*storage.Account, error) {
	findings, err := accountsStorage.FindByID(cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}

	switch len(findings) {
	case 0:
		return nil, errors.New("account not found")

	case 1:
		return findings[0], nil

	default:
		idx := slices.IndexFunc(findings, func(account *storage.Account) bool {
			return strings.EqualFold(account.Server, cmd.String(flags.FlgServer))
		})

		if idx == -1 {
			return nil, errors.New("account not found")
		}

		if !cmd.IsSet(flags.FlgServer) {
			log.Warn("Multiple accounts corresponding to the account ID were found on different servers.")

			for _, finding := range findings {
				log.Warn("account",
					slog.String("id", finding.GetID()),
					slog.String("server", finding.Server),
				)
			}

			return nil, errors.New("multiple accounts matching account ID: an explicit server is required")
		}

		return findings[idx], nil
	}
}
