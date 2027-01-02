package storage

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-acme/lego/v5/acme"
	"github.com/go-acme/lego/v5/certcrypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountsStorage_GetRootPath(t *testing.T) {
	basePath := t.TempDir()

	storage := NewAccountsStorage(basePath)

	assert.Truef(t, strings.HasPrefix(storage.GetRootPath(), basePath),
		"%s is not prefixed with %s", storage.GetRootPath(), basePath)

	rootPath, err := filepath.Rel(basePath, storage.GetRootPath())
	require.NoError(t, err)

	assert.Equal(t, baseAccountsRootFolderName, rootPath)
}

func TestAccountsStorage_Save(t *testing.T) {
	basePath := t.TempDir()

	storage := NewAccountsStorage(basePath)

	accountID := "test@example.com"
	keyType := certcrypto.RSA4096

	privateKey, err := certcrypto.GeneratePrivateKey(keyType)
	require.NoError(t, err)

	account := &Account{
		Email:   "account@example.com",
		ID:      accountID,
		Server:  "https://example.com/dir",
		KeyType: keyType,
		Registration: &acme.ExtendedAccount{
			Account: acme.Account{
				Status:                 "valid",
				Contact:                []string{"mailto:contact@example.com"},
				TermsOfServiceAgreed:   true,
				Orders:                 "https://ame.example.com/orders/123456",
				OnlyReturnExisting:     true,
				ExternalAccountBinding: []byte(`"EAB"`),
			},
			Location: "https://ame.example.com",
		},
		key: privateKey,
	}

	server, err := url.Parse(account.Server)
	require.NoError(t, err)

	accountFilePath := storage.getAccountFilePath(server, accountID)

	err = os.MkdirAll(filepath.Dir(accountFilePath), 0o755)
	require.NoError(t, err)

	err = storage.Save(account)
	require.NoError(t, err)

	require.FileExists(t, accountFilePath)
	assert.NoFileExists(t, storage.getAccountKeyPath(server, accountID))

	file, err := os.ReadFile(accountFilePath)
	require.NoError(t, err)

	expected, err := os.ReadFile(filepath.Join("testdata", accountFileName))
	require.NoError(t, err)

	assert.JSONEq(t, string(expected), string(file))
}

func TestAccountsStorage_Delete(t *testing.T) {
	basePath := t.TempDir()
	storage := NewAccountsStorage(basePath)

	server := "https://example.com/dir"
	accountID := "test@example.com"
	email := "account@example.com"
	keyType := certcrypto.RSA4096

	srv, err := url.Parse(server)
	require.NoError(t, err)

	account, err := storage.Get(server, keyType, email, accountID)
	require.NoError(t, err)

	err = storage.Save(account)
	require.NoError(t, err)

	accountFilePath := storage.getAccountFilePath(srv, account.GetID())

	require.DirExists(t, filepath.Dir(accountFilePath))

	err = storage.Delete(account)
	require.NoError(t, err)

	require.NoDirExists(t, filepath.Dir(accountFilePath))
}

func TestAccountsStorage_Get_newAccount(t *testing.T) {
	storage := NewAccountsStorage(t.TempDir())

	email := "test@example.com"
	keyType := certcrypto.RSA4096

	server, err := url.Parse("https://example.com/dir")
	require.NoError(t, err)

	account, err := storage.Get(server.String(), keyType, email, "")
	require.NoError(t, err)

	assert.Equal(t, email, account.GetEmail())
	assert.Equal(t, email, account.GetID())
	assert.Nil(t, account.GetRegistration())
	assert.NotNil(t, account.GetPrivateKey())
	assert.False(t, account.NeedsRecovery)

	assert.FileExists(t, storage.getAccountFilePath(server, email))
	assert.FileExists(t, storage.getAccountKeyPath(server, email))
}

func TestAccountsStorage_Get_existingAccount(t *testing.T) {
	storage := NewAccountsStorage(t.TempDir())

	accountID := "test@example.com"
	email := "account@example.com"
	keyType := certcrypto.RSA4096

	server, err := url.Parse("https://example.com/dir")
	require.NoError(t, err)

	existingAccount := &Account{
		ID:      accountID,
		Email:   email,
		KeyType: keyType,
		Server:  server.String(),
		Registration: &acme.ExtendedAccount{
			Account: acme.Account{
				Status: "valid",
			},
			Location: "https://example.org/acme/acct/123456",
		},
	}

	createFakeAccountFile(t, storage, server, accountID, existingAccount)

	privateKey, err := certcrypto.GeneratePrivateKey(keyType)
	require.NoError(t, err)

	err = os.WriteFile(storage.getAccountKeyPath(server, accountID), certcrypto.PEMEncode(privateKey), 0o600)
	require.NoError(t, err)

	account, err := storage.Get(server.String(), keyType, "", accountID)
	require.NoError(t, err)

	assert.Equal(t, email, account.GetEmail())
	assert.Equal(t, accountID, account.GetID())
	assert.Equal(t, keyType, account.KeyType)
	assert.Equal(t, "https://example.com/dir", account.Server)
	assert.False(t, account.NeedsRecovery)

	expectedRegistration := &acme.ExtendedAccount{
		Account: acme.Account{
			Status: "valid",
		},
		Location: "https://example.org/acme/acct/123456",
	}

	assert.Equal(t, expectedRegistration, account.GetRegistration())

	assert.NotNil(t, account.GetPrivateKey())
}

func TestAccountsStorage_Get_existingAccount_withoutPrivateKey(t *testing.T) {
	storage := NewAccountsStorage(t.TempDir())

	accountID := "test@example.com"
	email := "account@example.com"
	keyType := certcrypto.EC256

	server, err := url.Parse("https://example.com/dir")
	require.NoError(t, err)

	existingAccount := &Account{
		ID:      accountID,
		Email:   email,
		KeyType: keyType,
		Server:  server.String(),
		Registration: &acme.ExtendedAccount{
			Account: acme.Account{
				Status: "valid",
			},
			Location: "https://example.org/wrong/acct/123456",
		},
	}

	createFakeAccountFile(t, storage, server, accountID, existingAccount)

	account, err := storage.Get(server.String(), keyType, "", accountID)
	require.NoError(t, err)

	assert.Equal(t, email, account.GetEmail())
	assert.Equal(t, accountID, account.GetID())
	assert.Equal(t, keyType, account.KeyType)
	assert.Equal(t, "https://example.com/dir", account.Server)
	assert.Nil(t, account.GetRegistration())
	assert.False(t, account.NeedsRecovery)

	assert.NotNil(t, account.GetPrivateKey())
}

func TestAccountsStorage_Get_existingAccount_withoutRegistration(t *testing.T) {
	storage := NewAccountsStorage(t.TempDir())

	accountID := "test@example.com"
	email := "account@example.com"
	keyType := certcrypto.EC256

	server, err := url.Parse("https://example.com/dir")
	require.NoError(t, err)

	existingAccount := &Account{
		ID:      accountID,
		Email:   email,
		KeyType: keyType,
		Server:  server.String(),
	}

	createFakeAccountFile(t, storage, server, accountID, existingAccount)

	privateKey, err := certcrypto.GeneratePrivateKey(keyType)
	require.NoError(t, err)

	err = os.WriteFile(storage.getAccountKeyPath(server, accountID), certcrypto.PEMEncode(privateKey), 0o600)
	require.NoError(t, err)

	account, err := storage.Get(server.String(), keyType, "", accountID)
	require.NoError(t, err)

	assert.Equal(t, email, account.GetEmail())
	assert.Equal(t, accountID, account.GetID())
	assert.Equal(t, keyType, account.KeyType)
	assert.Equal(t, "https://example.com/dir", account.Server)
	assert.Nil(t, account.GetRegistration())
	assert.True(t, account.NeedsRecovery)

	assert.NotNil(t, account.GetPrivateKey())
}

func TestAccountsStorage_Get_existingAccount_differentKeyType(t *testing.T) {
	tests := []struct {
		desc        string
		accountType certcrypto.KeyType
	}{
		{
			desc:        "legacy account without key type",
			accountType: "",
		},
		{
			desc:        "account with a wrong key type",
			accountType: certcrypto.RSA4096,
		},
	}

	for _, test := range tests {
		t.Run(test.desc, func(t *testing.T) {
			storage := NewAccountsStorage(t.TempDir())

			accountID := "test@example.com"

			server, err := url.Parse("https://example.com/dir")
			require.NoError(t, err)

			privateKey, err := certcrypto.GeneratePrivateKey(certcrypto.EC256)
			require.NoError(t, err)

			createFakeAccountFile(t, storage, server, accountID, &Account{
				ID:      accountID,
				KeyType: test.accountType,
				Server:  server.String(),
				Registration: &acme.ExtendedAccount{
					Account: acme.Account{Status: "valid"},
				},
				key: privateKey,
			})

			account, err := storage.Get(server.String(), certcrypto.RSA2048, "", accountID)
			require.NoError(t, err)

			assert.Equal(t, certcrypto.EC256, account.KeyType)
			assert.Equal(t, privateKey, account.GetPrivateKey())

			saved, err := ReadJSONFile[Account](storage.getAccountFilePath(server, accountID))
			require.NoError(t, err)

			assert.Equal(t, certcrypto.EC256, saved.KeyType)
		})
	}
}

func TestAccountsStorage_Exists(t *testing.T) {
	const serverURL = "https://example.com/dir"

	server, err := url.Parse(serverURL)
	require.NoError(t, err)

	testCases := []struct {
		desc      string
		server    string
		email     string
		accountID string
		existing  string // effective account ID of the stored account
		expected  assert.BoolAssertionFunc
		expectErr require.ErrorAssertionFunc
	}{
		{
			desc:      "existing account by ID",
			server:    serverURL,
			accountID: "my-id",
			existing:  "my-id",
			expected:  assert.True,
			expectErr: require.NoError,
		},
		{
			desc:      "existing account by email",
			server:    serverURL,
			email:     "account@example.com",
			existing:  "account@example.com",
			expected:  assert.True,
			expectErr: require.NoError,
		},
		{
			desc:      "ID takes precedence over email",
			server:    serverURL,
			email:     "account@example.com",
			accountID: "my-id",
			existing:  "my-id",
			expected:  assert.True,
			expectErr: require.NoError,
		},
		{
			desc:      "default account ID",
			server:    serverURL,
			existing:  GetEffectiveAccountID("", ""),
			expected:  assert.True,
			expectErr: require.NoError,
		},
		{
			desc:      "no account stored",
			server:    serverURL,
			email:     "account@example.com",
			expected:  assert.False,
			expectErr: require.NoError,
		},
		{
			desc:      "different account stored",
			server:    serverURL,
			email:     "account@example.com",
			existing:  "other@example.com",
			expected:  assert.False,
			expectErr: require.NoError,
		},
		{
			desc:      "different server",
			server:    "https://other.example.com/dir",
			accountID: "my-id",
			existing:  "my-id",
			expected:  assert.False,
			expectErr: require.NoError,
		},
		{
			desc:      "invalid server URL",
			server:    "://invalid",
			accountID: "my-id",
			existing:  "my-id",
			expected:  assert.True,
			expectErr: require.Error,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			storage := NewAccountsStorage(t.TempDir())

			if test.existing != "" {
				createFakeAccountFile(t, storage, server, test.existing, &Account{ID: test.existing})
			}

			exists, err := storage.Exists(test.server, test.email, test.accountID)
			test.expectErr(t, err)

			test.expected(t, exists)
		})
	}
}

func TestAccountsStorage_FindByID(t *testing.T) {
	type stored struct {
		server string
		id     string
	}

	testCases := []struct {
		desc            string
		email           string
		accountID       string
		stored          []stored
		expectedServers []string
	}{
		{
			desc:      "by ID, multiple servers",
			accountID: "my-id",
			stored: []stored{
				{server: "https://one.example.com/dir", id: "my-id"},
				{server: "https://two.example.com/dir", id: "my-id"},
				{server: "https://one.example.com/dir", id: "other-id"},
			},
			expectedServers: []string{"https://one.example.com/dir", "https://two.example.com/dir"},
		},
		{
			desc:  "by email",
			email: "account@example.com",
			stored: []stored{
				{server: "https://one.example.com/dir", id: "account@example.com"},
				{server: "https://one.example.com/dir", id: "other@example.com"},
			},
			expectedServers: []string{"https://one.example.com/dir"},
		},
		{
			desc:      "ID takes precedence over email",
			email:     "account@example.com",
			accountID: "my-id",
			stored: []stored{
				{server: "https://one.example.com/dir", id: "account@example.com"},
				{server: "https://one.example.com/dir", id: "my-id"},
			},
			expectedServers: []string{"https://one.example.com/dir"},
		},
		{
			desc:      "no match",
			accountID: "my-id",
			stored: []stored{
				{server: "https://one.example.com/dir", id: "other-id"},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			storage := NewAccountsStorage(t.TempDir())

			for _, s := range test.stored {
				server, err := url.Parse(s.server)
				require.NoError(t, err)

				privateKey, err := certcrypto.GeneratePrivateKey(certcrypto.EC384)
				require.NoError(t, err)

				createFakeAccountFile(t, storage, server, s.id, &Account{
					ID:      s.id,
					Email:   "account@example.com",
					KeyType: certcrypto.EC384,
					Server:  server.String(),
					Registration: &acme.ExtendedAccount{
						Account: acme.Account{Status: "valid"},
					},
					key: privateKey,
				})
			}

			accounts, err := storage.FindByID(test.email, test.accountID)
			require.NoError(t, err)

			var servers []string

			for _, account := range accounts {
				servers = append(servers, account.Server)

				assert.Equal(t, GetEffectiveAccountID(test.email, test.accountID), account.GetID())
				assert.NotNil(t, account.GetPrivateKey())
			}

			assert.ElementsMatch(t, test.expectedServers, servers)
		})
	}
}

func createFakeAccountFile(t *testing.T, storage *AccountsStorage, server *url.URL, accountID string, existingAccount *Account) {
	t.Helper()

	accountFilePath := storage.getAccountFilePath(server, accountID)

	err := os.MkdirAll(filepath.Dir(accountFilePath), 0o700)
	require.NoError(t, err)

	file, err := os.Create(accountFilePath)
	require.NoError(t, err)

	t.Cleanup(func() { _ = file.Close() })

	err = json.NewEncoder(file).Encode(existingAccount)
	require.NoError(t, err)

	if existingAccount.key != nil {
		err = savePrivateKey(storage.getAccountKeyPath(server, accountID), existingAccount.key)
		require.NoError(t, err)
	}
}
