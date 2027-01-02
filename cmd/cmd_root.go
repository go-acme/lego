package cmd

import (
	"context"
	"errors"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/root"
	"github.com/urfave/cli/v3"
)

// CreateRootCommand Creates the root CLI command.
func CreateRootCommand() *cli.Command {
	return &cli.Command{
		Name:                  "lego",
		Usage:                 "ACME client written in Go",
		EnableShellCompletion: true,
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			setUpLogger(cmd, nil)

			if cmd.NArg() > 0 && cmd.Command(cmd.Args().First()) == nil {
				return ctx, errors.New("unknown command")
			}

			return flags.RootFlagsValidation(ctx, cmd)
		},
		Action:   rootRun,
		Flags:    flags.CreateRootFlags(),
		Commands: createCommands(),
	}
}

// createCommands Creates all CLI commands.
func createCommands() []*cli.Command {
	return []*cli.Command{
		createRun(),
		createCertificates(),
		createAccounts(),
		createArchives(),
		createValidate(),
		createDNSHelp(),
		createMigrate(),
	}
}

func rootRun(ctx context.Context, cmd *cli.Command) error {
	cfg, err := loadConfiguration(cmd)
	if err != nil {
		return err
	}

	options := root.Options{
		RenewForce: cmd.Bool(flags.FlgRenewForce),
		Filter:     newFilter(cmd),
	}

	processor := root.NewProcessor(cfg, options)

	return processor.Process(ctx)
}

func newFilter(cmd *cli.Command) *configuration.Filter {
	accountIDs := cmd.StringSlice(flags.FlgAccountFilter)
	certIDs := cmd.StringSlice(flags.FlgCertFilter)

	if len(accountIDs) == 0 && len(certIDs) == 0 {
		return nil
	}

	return &configuration.Filter{
		AccountIDs:     accountIDs,
		CertificateIDs: certIDs,
	}
}
