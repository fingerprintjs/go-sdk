package test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	fingerprint "github.com/fingerprintjs/go-sdk/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// noNetwork fails the test if the client sends any request.
func noNetwork(t *testing.T) fingerprint.ConfigOption {
	return fingerprint.WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request to %s", r.URL)
		return nil, errors.New("network disabled in test")
	})})
}

// customerFingerprintAPI implements the frozen fingerprint.API the way customers using
// the deprecated WithFingerprintAPI do: building requests with ApiService set to itself.
type customerFingerprintAPI struct{}

var _ fingerprint.API = customerFingerprintAPI{} //nolint:staticcheck // intentionally exercises the deprecated API to verify backward compatibility

func (m customerFingerprintAPI) DeleteVisitorData(string) fingerprint.APIDeleteVisitorDataRequest {
	return fingerprint.APIDeleteVisitorDataRequest{ApiService: m}
}

func (customerFingerprintAPI) DeleteVisitorDataExecute(context.Context, fingerprint.APIDeleteVisitorDataRequest) (*http.Response, error) {
	return &http.Response{StatusCode: 200}, nil
}

func (m customerFingerprintAPI) GetEvent(string) fingerprint.APIGetEventRequest {
	return fingerprint.APIGetEventRequest{ApiService: m}
}

func (customerFingerprintAPI) GetEventExecute(context.Context, fingerprint.APIGetEventRequest) (*fingerprint.Event, *http.Response, error) {
	return &fingerprint.Event{}, &http.Response{StatusCode: 200}, nil
}

func (m customerFingerprintAPI) SearchEvents() fingerprint.APISearchEventsRequest {
	return fingerprint.APISearchEventsRequest{ApiService: m}
}

func (customerFingerprintAPI) SearchEventsExecute(context.Context, fingerprint.APISearchEventsRequest) (*fingerprint.EventSearch, *http.Response, error) {
	return &fingerprint.EventSearch{}, &http.Response{StatusCode: 200}, nil
}

func (m customerFingerprintAPI) UpdateEvent(string) fingerprint.APIUpdateEventRequest {
	return fingerprint.APIUpdateEventRequest{ApiService: m}
}

func (customerFingerprintAPI) UpdateEventExecute(context.Context, fingerprint.APIUpdateEventRequest) (*http.Response, error) {
	return &http.Response{StatusCode: 200}, nil
}

// A WithFingerprintAPI mock written against v8.10.1 must keep compiling and handling the
// original methods now that fingerprint.API is frozen and the generated API has grown.
func TestWithFingerprintAPI(t *testing.T) {
	t.Run("routes the original methods to the custom API without calling the API", func(t *testing.T) {
		client := fingerprint.New(
			fingerprint.WithAPIKey("api_key"),
			noNetwork(t),
			//nolint:staticcheck // intentionally exercises the deprecated option to verify backward compatibility
			fingerprint.WithFingerprintAPI(customerFingerprintAPI{}),
		)

		_, res, err := client.GetEvent(context.Background(), "event-id")
		require.NoError(t, err)
		assert.Equal(t, 200, res.StatusCode)

		_, res, err = client.SearchEvents(context.Background(), fingerprint.NewSearchEventsRequest())
		require.NoError(t, err)
		assert.Equal(t, 200, res.StatusCode)

		res, err = client.UpdateEvent(context.Background(), "event-id", fingerprint.EventUpdate{})
		require.NoError(t, err)
		assert.Equal(t, 200, res.StatusCode)

		res, err = client.DeleteVisitorData(context.Background(), "visitor-id")
		require.NoError(t, err)
		assert.Equal(t, 200, res.StatusCode)
	})
}
