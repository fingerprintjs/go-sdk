package fingerprint

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/fingerprintjs/go-sdk/v8/internal/openapi"
)

// ErrNotImplemented is returned when a client's custom implementation doesn't support a method.
// No request is sent. See [LabelsClient].
var ErrNotImplemented = errors.New("method not implemented by the custom client implementation")

// LabelsClient has the Fraud Labels methods. To mock label calls, the type you pass to
// [WithClientInterface] must implement LabelsClient too. [fingerprinttest.MockClient] already does.
//
// If your type doesn't implement it, or the client was created with [WithFingerprintAPI], label
// methods return [ErrNotImplemented].
//
// A mock with a missing method still compiles. To catch that, add this line to your mock:
//
//	var _ fingerprint.LabelsClient = (*myMock)(nil)
//
// [fingerprinttest.MockClient]: https://pkg.go.dev/github.com/fingerprintjs/go-sdk/fingerprinttest#MockClient
type LabelsClient interface {
	GetLabelSubmission(ctx context.Context, sourceID string) (*LabelSubmission, *http.Response, error)
	SubmitEventFraudLabels(ctx context.Context, req LabelSubmissionEventRequest) (*LabelSubmissionEventResult, *http.Response, error)
	SubmitBulkFraudLabels(ctx context.Context, req LabelSubmissionBulkRequest) (*LabelSubmissionBulkResult, *http.Response, error)
	StartFraudLabelsUpload(ctx context.Context, req LabelSubmissionUploadRequest) (*LabelSubmissionUploadDestination, *http.Response, error)
	ListLabelSubmissions(ctx context.Context, req ListLabelSubmissionsRequest) (*LabelSubmissionSearch, *http.Response, error)
}

var _ LabelsClient = (*Client)(nil)

// labelsClient returns the custom client to call, or nil to call the API. It returns an error if
// the custom client doesn't support label methods.
func (c *Client) labelsClient(op string) (LabelsClient, error) {
	if c.clientInterface != nil {
		if m, ok := c.clientInterface.(LabelsClient); ok {
			return m, nil
		}
		return nil, fmt.Errorf("%s: %T does not implement fingerprint.LabelsClient: %w", op, c.clientInterface, ErrNotImplemented)
	}
	if _, ok := c.api.FingerprintAPI.(apiAdapter); ok {
		return nil, fmt.Errorf("%s: not available on a client created with WithFingerprintAPI, use WithClientInterface: %w", op, ErrNotImplemented)
	}
	return nil, nil
}

// GetLabelSubmission gets a label submission by its source ID. A value that is not a valid
// identifier is rejected with [ErrInvalidArgument] before a request is sent. See
// [openapi.FingerprintAPI.GetLabelSubmission] for details.
func (c *Client) GetLabelSubmission(ctx context.Context, sourceID string) (*LabelSubmission, *http.Response, error) {
	m, err := c.labelsClient("GetLabelSubmission")
	if err != nil {
		return nil, nil, err
	}
	if m != nil {
		return m.GetLabelSubmission(ctx, sourceID)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.GetLabelSubmission(sourceID).Execute(ctx)
}

// SubmitEventFraudLabels submits fraud labels for a single event. A 422 returns an error with a
// [LabelSubmissionRejectedError], which [AsLabelSubmissionRejectedError] reads. See
// [openapi.FingerprintAPI.SubmitEventFraudLabels] for details.
func (c *Client) SubmitEventFraudLabels(ctx context.Context, req LabelSubmissionEventRequest) (*LabelSubmissionEventResult, *http.Response, error) {
	m, err := c.labelsClient("SubmitEventFraudLabels")
	if err != nil {
		return nil, nil, err
	}
	if m != nil {
		return m.SubmitEventFraudLabels(ctx, req)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.SubmitEventFraudLabels().LabelSubmissionEventRequest(req).Execute(ctx)
}

// SubmitBulkFraudLabels submits fraud labels for a batch of events. Check on the submission with
// [Client.GetLabelSubmission]. A 422 returns an error with a [LabelSubmissionRejectedError], which
// [AsLabelSubmissionRejectedError] reads. See [openapi.FingerprintAPI.SubmitBulkFraudLabels] for details.
func (c *Client) SubmitBulkFraudLabels(ctx context.Context, req LabelSubmissionBulkRequest) (*LabelSubmissionBulkResult, *http.Response, error) {
	m, err := c.labelsClient("SubmitBulkFraudLabels")
	if err != nil {
		return nil, nil, err
	}
	if m != nil {
		return m.SubmitBulkFraudLabels(ctx, req)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.SubmitBulkFraudLabels().LabelSubmissionBulkRequest(req).Execute(ctx)
}

// StartFraudLabelsUpload starts a CSV upload of fraud labels. Check on the submission with
// [Client.GetLabelSubmission]. See [openapi.FingerprintAPI.StartFraudLabelsUpload] for details.
func (c *Client) StartFraudLabelsUpload(ctx context.Context, req LabelSubmissionUploadRequest) (*LabelSubmissionUploadDestination, *http.Response, error) {
	m, err := c.labelsClient("StartFraudLabelsUpload")
	if err != nil {
		return nil, nil, err
	}
	if m != nil {
		return m.StartFraudLabelsUpload(ctx, req)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.StartFraudLabelsUpload().LabelSubmissionUploadRequest(req).Execute(ctx)
}

// ListLabelSubmissionsRequest holds the filters for [Client.ListLabelSubmissions].
type ListLabelSubmissionsRequest = openapi.ApiListLabelSubmissionsRequest

// NewListLabelSubmissionsRequest creates a request for [Client.ListLabelSubmissions]. See
// [openapi.FingerprintAPI.ListLabelSubmissions] for details.
func NewListLabelSubmissionsRequest() ListLabelSubmissionsRequest {
	return ListLabelSubmissionsRequest{}
}

// ListLabelSubmissions lists label submissions. To build the request, use
// [NewListLabelSubmissionsRequest]. See [openapi.FingerprintAPI.ListLabelSubmissions] for details.
func (c *Client) ListLabelSubmissions(ctx context.Context, req ListLabelSubmissionsRequest) (*LabelSubmissionSearch, *http.Response, error) {
	m, err := c.labelsClient("ListLabelSubmissions")
	if err != nil {
		return nil, nil, err
	}
	if m != nil {
		return m.ListLabelSubmissions(ctx, req)
	}

	ctx = c.withRegion(ctx)
	ctx = c.withAPIKey(ctx)
	return c.api.FingerprintAPI.ListLabelSubmissionsExecute(ctx, req)
}
