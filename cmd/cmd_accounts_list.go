package cmd

import (
	"context"
	"crypto"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/go-acme/lego/v5/cmd/internal/flags"
	"github.com/go-acme/lego/v5/cmd/internal/storage"
	"github.com/go-acme/lego/v5/log"
	"github.com/go-jose/go-jose/v4"
	"github.com/mattn/go-zglob"
	"github.com/urfave/cli/v3"
)

type ListAccount struct {
	*storage.Account

	Path       string `json:"path,omitempty"`
	Thumbprint string `json:"thumbprint,omitempty"`
}

func createAccountsList() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "Display information about accounts.",
		Action: listAccounts,
		Flags:  flags.CreateListFlags(),
	}
}

func listAccounts(_ context.Context, cmd *cli.Command) error {
	basePath := cmd.String(flags.FlgPath)

	cfg, err := loadConfiguration(cmd)
	if err == nil {
		log.Debug("Configuration loaded from a file.", slog.String("cmd", "accounts list"))

		basePath = cfg.Storage
	}

	if cmd.Bool(flags.FlgFormatJSON) {
		return listAccountsJSON(basePath)
	}

	return listAccountsText(basePath)
}

func listAccountsText(basePath string) error {
	accounts, err := readAccounts(basePath)
	if err != nil {
		return err
	}

	if len(accounts) == 0 {
		fmt.Println("No accounts were found.")
		return nil
	}

	fmt.Println("Found the following accounts:")

	for _, account := range accounts {
		fmt.Println(account.GetID())
		fmt.Println("├── Email:", account.Email)
		fmt.Println("├── Server:", account.Server)
		fmt.Println("├── Key Type:", account.KeyType)

		if account.Thumbprint != "" {
			fmt.Println("├── Thumbprint:", account.Thumbprint)
		}

		if account.Registration != nil && account.Registration.Location != "" {
			fmt.Println("├── Account URL:", account.Registration.Location)
		}

		fmt.Println("└── Path:", account.Path)
		fmt.Println()
	}

	return nil
}

func listAccountsJSON(basePath string) error {
	accounts, err := readAccounts(basePath)
	if err != nil {
		return err
	}

	return json.NewEncoder(os.Stdout).Encode(accounts)
}

func readAccounts(basePath string) ([]ListAccount, error) {
	accountsStorage := storage.NewAccountsStorage(basePath)

	matches, err := zglob.Glob(filepath.Join(accountsStorage.GetRootPath(), "**", "account.json"))
	if err != nil {
		return nil, err
	}

	var accounts []ListAccount

	for _, filename := range matches {
		account, err := storage.ReadJSONFile[storage.Account](filename)
		if err != nil {
			return nil, err
		}

		listAccount := ListAccount{
			Account: account,
			Path:    filename,
		}

		listAccount.Thumbprint, err = getThumbprint(filename, account)
		if err != nil {
			log.Warn("Failed to get thumbprint from account", slog.String("filename", filename))
		}

		accounts = append(accounts, listAccount)
	}

	return accounts, nil
}

// getThumbprint returns the thumbprint of the account key, as used in the key authorizations.
// https://datatracker.ietf.org/doc/html/rfc8555#section-8.1
// https://datatracker.ietf.org/doc/html/rfc7638
func getThumbprint(filename string, account *storage.Account) (string, error) {
	key, err := storage.ReadPrivateKeyFile(filepath.Join(filepath.Dir(filename), account.GetID()+".key"))
	if err != nil {
		return "", err
	}

	jwk := &jose.JSONWebKey{Key: key.Public()}

	sum, err := jwk.Thumbprint(crypto.SHA256)
	if err != nil {
		return "", fmt.Errorf("compute the account thumbprint: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(sum), nil
}
