package fingerprint

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The adapter must not hold the real service, so a client built as a fake can't call the API.
func TestWithFingerprintAPIDoesNotKeepRealService(t *testing.T) {
	c := New(WithFingerprintAPI(nil))

	adapter, ok := c.api.FingerprintAPI.(apiAdapter)

	require.True(t, ok)
	require.Nil(t, adapter.FingerprintAPI)
}
