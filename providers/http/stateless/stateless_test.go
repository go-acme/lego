package stateless

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHTTPProvider(t *testing.T) {
	provider := NewHTTPProvider()

	err := provider.Present(t.Context(), "example.com", "token", "token.thumbprint")
	require.NoError(t, err)

	err = provider.CleanUp(t.Context(), "example.com", "token", "token.thumbprint")
	require.NoError(t, err)
}

func TestHTTPProvider_Present_invalidKeyAuth(t *testing.T) {
	provider := NewHTTPProvider()

	err := provider.Present(t.Context(), "example.com", "token", "other.thumbprint")
	require.EqualError(t, err, "stateless: invalid key authorization: it must start with the token")
}
