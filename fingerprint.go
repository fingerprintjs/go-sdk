package fingerprint

import (
	"context"
	"fmt"
	"net/http"

	"github.com/fingerprintjs/go-sdk/v8/internal/openapi"
)

// API is the interface that WithFingerprintAPI accepts. New endpoints will not be added to it.
//
// Deprecated: Use ClientInterface instead to mock calls to the Server API.
type API interface {
	DeleteVisitorData(visitorID string) APIDeleteVisitorDataRequest
	DeleteVisitorDataExecute(ctx context.Context, r APIDeleteVisitorDataRequest) (*http.Response, error)
	GetEvent(eventID string) APIGetEventRequest
	GetEventExecute(ctx context.Context, r APIGetEventRequest) (*Event, *http.Response, error)
	SearchEvents() APISearchEventsRequest
	SearchEventsExecute(ctx context.Context, r APISearchEventsRequest) (*EventSearch, *http.Response, error)
	UpdateEvent(eventID string) APIUpdateEventRequest
	UpdateEventExecute(ctx context.Context, r APIUpdateEventRequest) (*http.Response, error)
}

type APIDeleteVisitorDataRequest = openapi.ApiDeleteVisitorDataRequest
type APIGetEventRequest = openapi.ApiGetEventRequest
type APISearchEventsRequest = openapi.ApiSearchEventsRequest
type APIUpdateEventRequest = openapi.ApiUpdateEventRequest

var integrationInfo = fmt.Sprintf(`fingerprint-pro-server-go-sdk/%s`, Version)

type sdkIdentTransport struct {
	base http.RoundTripper
}

func (t *sdkIdentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clonedReq := req.Clone(req.Context())
	query := clonedReq.URL.Query()
	query.Add("ii", integrationInfo)
	clonedReq.URL.RawQuery = query.Encode()

	return t.base.RoundTrip(clonedReq)
}

// Client is the main client for interacting with the Fingerprint API.
type Client struct {
	api             *openapi.APIClient
	clientInterface ClientInterface
	region          Region
	apiKey          string
	baseURL         string
}

// New creates a new Fingerprint API client with the given configuration options.
func New(opts ...ConfigOption) *Client {
	cfg := openapi.NewConfiguration()
	httpClient := &http.Client{
		Transport: &sdkIdentTransport{base: http.DefaultTransport},
	}
	cfg.HTTPClient = httpClient
	c := &Client{
		api:    openapi.NewAPIClient(cfg),
		region: RegionUS,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.baseURL != "" {
		cfg.Servers = openapi.ServerConfigurations{
			{URL: c.baseURL},
		}
	}

	return c
}

func (c *Client) withRegion(ctx context.Context) context.Context {
	if ctx.Value(openapi.ContextServerIndex) != nil {
		return ctx
	}
	return withRegionContext(ctx, c.api.GetConfig(), c.region)
}

func (c *Client) withAPIKey(ctx context.Context) context.Context {
	if ctx.Value(openapi.ContextAccessToken) != nil {
		return ctx
	}

	return context.WithValue(ctx, openapi.ContextAccessToken, c.apiKey)
}

// GetEventOption is a functional option for configuring [Client.GetEvent] requests.
type GetEventOption func(request *openapi.ApiGetEventRequest)

// WithRulesetID sets the ruleset ID for the [Client.GetEvent] request.
func WithRulesetID(rulesetID string) GetEventOption {
	return func(request *openapi.ApiGetEventRequest) {
		*request = request.RulesetID(rulesetID)
	}
}

// GetEvent retrieves an event by event ID. See [openapi.FingerprintAPI.GetEvent] for details.
// Parameters:
//   - ctx: context for cancellation, deadlines, and authentication.
//   - eventID: unique [event identifier]. A value that is not a valid identifier is rejected with
//     an error before a request is sent.
//   - opts: Optional functional options that modify the query parameters, it can be used to pass optional ruleset ID to evaluate. Defaults to none.
//
// Using Rulesets:
// Provide a rulesetID query parameter to evaluate the event against a ruleset. To learn more, refer to example located in [example/getEventWithRulesetEvaluation.go].
//
// [event identifier]: https://docs.fingerprint.com/reference/js-agent-get-function#event_id
// [example/getEventWithRulesetEvaluation.go]: https://github.com/fingerprintjs/go-sdk/blob/main/example/getEventWithRulesetEvaluation.go
func (c *Client) GetEvent(ctx context.Context, eventID string, opts ...GetEventOption) (*Event, *http.Response, error) {
	if c.clientInterface != nil {
		return c.clientInterface.GetEvent(ctx, eventID, opts...)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)

	req := c.api.FingerprintAPI.GetEvent(eventID)

	for _, opt := range opts {
		opt(&req)
	}

	return req.Execute(ctx)
}

type SearchEventRequest = openapi.ApiSearchEventsRequest

// NewSearchEventsRequest creates a search event request. See [openapi.FingerprintAPI.SearchEvents] for details.
//
// The request can be configured using its builder methods to filter events by various criteria
// such as visitor ID, request ID, linked ID, IP address, and time range.
func NewSearchEventsRequest() SearchEventRequest {
	return SearchEventRequest{ApiService: nil}
}

// SearchEvents sends a search event request to retrieve a list of events matching the specified criteria.
// To build the request, use [NewSearchEventsRequest].
// See [openapi.FingerprintAPI.SearchEvents] for details.
//
// Parameters:
//   - ctx: context for cancellation, deadlines, and authentication.
//   - req: configured search request with filters (created using [NewSearchEventsRequest]).
//
// Returns a paginated list of events matching the search criteria.
func (c *Client) SearchEvents(ctx context.Context, req SearchEventRequest) (*EventSearch, *http.Response, error) {
	if c.clientInterface != nil {
		return c.clientInterface.SearchEvents(ctx, req)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.SearchEventsExecute(ctx, req)
}

// UpdateEvent updates an event by event ID. See [openapi.FingerprintAPI.UpdateEvent] for details.
//
// Parameters:
//   - ctx: context for cancellation, deadlines, and authentication.
//   - eventID: unique [event identifier] to update. A value that is not a valid identifier is
//     rejected with an error before a request is sent.
//   - eventUpdateReq: event update payload containing the fields to modify.
//
// This method allows you to modify event properties such as suspect status and other metadata.
//
// [event identifier]: https://docs.fingerprint.com/reference/js-agent-get-function#event_id
func (c *Client) UpdateEvent(ctx context.Context, eventID string, eventUpdateReq EventUpdate) (*http.Response, error) {
	if c.clientInterface != nil {
		return c.clientInterface.UpdateEvent(ctx, eventID, eventUpdateReq)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.UpdateEvent(eventID).EventUpdate(eventUpdateReq).Execute(ctx)
}

// DeleteVisitorData deletes all data associated with a visitor ID. See [openapi.FingerprintAPI.DeleteVisitorData] for details.
//
// Parameters:
//   - ctx: context for cancellation, deadlines, and authentication.
//   - visitorID: unique [visitor identifier] whose data should be deleted. A value that is not a
//     valid identifier is rejected with an error before a request is sent.
//
// This method permanently removes all events and data associated with the specified visitor.
// Use with caution as this operation cannot be undone.
//
// [visitor identifier]: https://docs.fingerprint.com/reference/js-agent-get-function#visitor_id
func (c *Client) DeleteVisitorData(ctx context.Context, visitorID string) (*http.Response, error) {
	if c.clientInterface != nil {
		return c.clientInterface.DeleteVisitorData(ctx, visitorID)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.DeleteVisitorData(visitorID).Execute(ctx)
}

// LabelsClient holds the label methods. WithClientInterface implementations can add them to mock label calls.
type LabelsClient interface {
	GetLabelSubmission(ctx context.Context, sourceID string) (*LabelSubmission, *http.Response, error)
}

var _ LabelsClient = (*Client)(nil)

func (c *Client) GetLabelSubmission(ctx context.Context, sourceID string) (*LabelSubmission, *http.Response, error) {
	if m, ok := c.clientInterface.(LabelsClient); ok {
		return m.GetLabelSubmission(ctx, sourceID)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.GetLabelSubmission(sourceID).Execute(ctx)
}
