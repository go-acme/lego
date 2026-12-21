package e2e

import (
	"io"
	"path/filepath"
	"testing"

	"github.com/go-acme/lego/v5/e2e/loader"
	"github.com/stretchr/testify/require"
)

func TestArchives_Purge(t *testing.T) {
	loader.CleanLegoFiles(t.Context())

	err := load.RunLego(t.Context(),
		"accounts", "register",
		"-m", testEmail1,
		"--accept-tos",
		"-s", caDirectory,
	)
	require.NoError(t, err)

	stdinReader, stdinWriter := io.Pipe()

	defer func() { _ = stdinReader.Close() }()

	go func() {
		defer func() { _ = stdinWriter.Close() }()

		_, _ = io.WriteString(stdinWriter, "Y\n")
	}()

	err = load.RunLegoWithInput(t.Context(),
		stdinReader,
		"accounts", "unregister",
		"-m", testEmail1,
		"-s", caDirectory,
	)
	require.NoError(t, err)

	pattern := filepath.FromSlash(".lego/archives/accounts/localhost_14000_lego@example.com_*.zip")

	archives, err := filepath.Glob(pattern)
	require.NoError(t, err)
	require.Len(t, archives, 1)

	// The archive is too recent to be purged.
	err = load.RunLego(t.Context(), "archives", "purge", "--max-age", "1h")
	require.NoError(t, err)

	archives, err = filepath.Glob(pattern)
	require.NoError(t, err)
	require.Len(t, archives, 1)

	err = load.RunLego(t.Context(), "archives", "purge", "--max-age", "0s")
	require.NoError(t, err)

	archives, err = filepath.Glob(pattern)
	require.NoError(t, err)
	require.Empty(t, archives)
}
