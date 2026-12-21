package cmd

import (
	"context"
	"log/slog"

	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/log"
	"github.com/urfave/cli/v3"
)

func createArchivesPurge() *cli.Command {
	return &cli.Command{
		Name:   "purge",
		Usage:  "Remove old archives.",
		Action: purgeArchives,
		Flags:  flags.CreateArchivesPurgeFlags(),
	}
}

func purgeArchives(_ context.Context, cmd *cli.Command) error {
	basePath := cmd.String(flags.FlgPath)

	cfg, err := loadConfiguration(cmd)
	if err == nil {
		log.Debug("Configuration loaded from a file.", slog.String("cmd", "archives purge"))

		basePath = cfg.Storage
	}

	return storage.NewArchiver(basePath).Purge(cmd.Duration(flags.FlgArchivesMaxAge))
}
