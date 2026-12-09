package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/go-acme/lego/v5/cmd/internal/configuration"
	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/log"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/urfave/cli/v3"
)

func createValidate() *cli.Command {
	return &cli.Command{
		Name:   "validate",
		Usage:  "Verify and validate the configuration file.",
		Action: validate,
		Flags:  flags.CreateValidateFlags(),
	}
}

func validate(_ context.Context, cmd *cli.Command) error {
	setUpLogger(cmd, nil)

	filename, err := getConfigurationPath(cmd)
	if err != nil {
		return err
	}

	// Verification: structure of the raw YAML file.
	err = configuration.Verify(filename)
	if err != nil {
		vErr, ok := errors.AsType[*jsonschema.ValidationError](err)
		if !ok {
			return fmt.Errorf("configuration verification: %w", err)
		}

		logDetailedOutput(vErr.DetailedOutput())

		return errors.New("configuration verification failed")
	}

	cfg, err := configuration.ReadConfiguration(filename)
	if err != nil {
		return err
	}

	configuration.ApplyDefaults(cfg)

	// Validation: functional/business rules.
	err = configuration.Validate(cfg)
	if err != nil {
		return fmt.Errorf("configuration validation: %w", err)
	}

	log.Info("The configuration file is valid.", slog.String("filepath", filename))

	return nil
}

func logDetailedOutput(unit *jsonschema.OutputUnit) {
	if len(unit.Errors) > 0 {
		for i := range unit.Errors {
			logDetailedOutput(&unit.Errors[i])
		}

		return
	}

	if unit.Error == nil {
		return
	}

	location := unit.InstanceLocation
	if location == "" {
		location = "/"
	}

	log.Error(unit.Error.String(), slog.String("location", location))
}
