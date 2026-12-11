package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/go-acme/lego/v5/certcrypto"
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

	keyType, err := certcrypto.ToKeyType(cmd.String(flags.FlgKeyType))
	if err != nil {
		return err
	}

	basePath := cmd.String(flags.FlgPath)

	accountsStorage := storage.NewAccountsStorage(basePath)

	exists, err := accountsStorage.Exists(cmd.String(flags.FlgServer), cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))
	if err != nil {
		return fmt.Errorf("exist account: %w", err)
	}

	if !exists {
		return errors.New("account does not exist")
	}

	account, err := accountsStorage.Get(cmd.String(flags.FlgServer), keyType, cmd.String(flags.FlgEmail), cmd.String(flags.FlgAccountID))
	if err != nil {
		return fmt.Errorf("get account: %w", err)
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
