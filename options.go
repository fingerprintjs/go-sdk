package fingerprint

import (
	"context"
	"net/http"

	"github.com/fingerprintjs/go-sdk/v8/internal/openapi"
)

// ConfigOption is a functional option for configuring the Client.
type ConfigOption func(*Client)

// WithRegion sets the region for API requests. See [Region] for available regions.
func WithRegion(region Region) ConfigOption {
	return func(c *Client) {
		c.region = region
	}
}

// WithAPIKey sets the API key for authenticating requests.
func WithAPIKey(apiKey string) ConfigOption {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

// WithBaseURL sets a custom base URL for API requests.
func WithBaseURL(baseURL string) ConfigOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

// WithHTTPClient sets a custom HTTP client for making requests.
// The client's transport will be wrapped to add SDK identification.
func WithHTTPClient(httpClient *http.Client) ConfigOption {
	return func(c *Client) {
		if httpClient == nil {
			return
		}

		// Perform a shallow copy to modify the transport without modifying the original
		cloned := *httpClient

		base := httpClient.Transport
		if base == nil {
			base = http.DefaultTransport
		}

		// Wrap the transport with our own
		cloned.Transport = &sdkIdentTransport{base: base}

		c.api.GetConfig().HTTPClient = &cloned
	}
}

// Deprecated: Use WithClientInterface instead.
// WithFingerprintAPI sets a custom Fingerprint API implementation.
//
// TODO(v9): remove WithFingerprintAPI, the API interface and apiAdapter.
func WithFingerprintAPI(fingerprintAPI API) ConfigOption {
	return func(c *Client) {
		c.api.FingerprintAPI = apiAdapter{user: fingerprintAPI}
	}
}

// apiAdapter routes the frozen API methods to the user's implementation.
// The embedded interface is nil and only satisfies openapi.FingerprintAPI. Client methods for
// operations added later must not reach it, so a client the user built as a fake never calls the API.
type apiAdapter struct {
	openapi.FingerprintAPI
	user API
}

func (a apiAdapter) DeleteVisitorData(visitorID string) APIDeleteVisitorDataRequest {
	return a.user.DeleteVisitorData(visitorID)
}

func (a apiAdapter) DeleteVisitorDataExecute(ctx context.Context, r APIDeleteVisitorDataRequest) (*http.Response, error) {
	return a.user.DeleteVisitorDataExecute(ctx, r)
}

func (a apiAdapter) GetEvent(eventID string) APIGetEventRequest {
	return a.user.GetEvent(eventID)
}

func (a apiAdapter) GetEventExecute(ctx context.Context, r APIGetEventRequest) (*Event, *http.Response, error) {
	return a.user.GetEventExecute(ctx, r)
}

func (a apiAdapter) SearchEvents() APISearchEventsRequest {
	return a.user.SearchEvents()
}

func (a apiAdapter) SearchEventsExecute(ctx context.Context, r APISearchEventsRequest) (*EventSearch, *http.Response, error) {
	return a.user.SearchEventsExecute(ctx, r)
}

func (a apiAdapter) UpdateEvent(eventID string) APIUpdateEventRequest {
	return a.user.UpdateEvent(eventID)
}

func (a apiAdapter) UpdateEventExecute(ctx context.Context, r APIUpdateEventRequest) (*http.Response, error) {
	return a.user.UpdateEventExecute(ctx, r)
}

// WithClientInterface sets a custom ClientInterface implementation.
func WithClientInterface(ci ClientInterface) ConfigOption {
	return func(c *Client) {
		c.clientInterface = ci
	}
}

// WithDebug enables or disables debug mode for the API client.
func WithDebug(debug bool) ConfigOption {
	return func(c *Client) {
		c.api.GetConfig().Debug = debug
	}
}
