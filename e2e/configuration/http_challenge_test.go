package configuration

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/go-acme/lego/v5/e2e/loader"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChallengeHTTP_Run_simple(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_blocked_domains(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-blocked-domains.yml"),
		"--log.level", "debug",
	)
	require.Error(t, err)

	raw, err := load.RunLegoCombinedOutput(t.Context(),
		"certificates", "list",
		"--json",
		"--config", filepath.Join("fixtures", "lego_http-blocked-domains.yml"),
	)
	require.NoError(t, err)

	type resource struct {
		Name string
	}

	var certs []resource

	err = json.Unmarshal(raw, &certs)
	require.NoError(t, err)

	expected := []resource{
		{Name: "good-1"},
		{Name: "good-2"},
	}

	assert.ElementsMatch(t, expected, certs)
}

func TestChallengeHTTP_Run_update(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// Add a new SAN, a new certificate should be issued without the renewal constraints.
	err = load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-update.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_profile_changed(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// Changing the profile, a new certificate should be issued without the renewal constraints.
	err = load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-renew_profile.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_renew_force(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)

	// The certificate is not due for renewal, but the renewal is forced.
	err = load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-simple.yml"),
		"--renew-force",
		"--cert-filter", "mycert",
		"--log.level", "debug",
	)
	require.NoError(t, err)
}

func TestChallengeHTTP_Run_file_server(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"--config", filepath.Join("fixtures", "lego_http-server.yml"),
		"--log.level", "debug",
	)
	require.NoError(t, err)
}
