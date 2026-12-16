package fingerprint

import (
	"context"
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

// Label methods return ErrNotImplemented on a WithFingerprintAPI client instead of calling the API.
func TestWithFingerprintAPIReturnsErrNotImplementedForNewOperations(t *testing.T) {
	c := New(WithFingerprintAPI(nil))

	_, _, err := c.GetLabelSubmission(context.Background(), "source-id")

	require.ErrorIs(t, err, ErrNotImplemented)
}
