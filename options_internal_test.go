package fingerprint

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The user's API has no label methods, so label requests must go to the real service.
func TestWithFingerprintAPIFallsThroughForNewOperations(t *testing.T) {
	c := New()
	real := c.api.FingerprintAPI

	WithFingerprintAPI(nil)(c)

	req := c.api.FingerprintAPI.GetLabelSubmission("source-id")
	require.Equal(t, real, req.ApiService)
}
