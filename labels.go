package fingerprint

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/fingerprintjs/go-sdk/v8/internal/openapi"
)

// ErrNotImplemented is returned when a custom implementation doesn't support a method.
// No request is sent to the API. See [LabelsClient].
var ErrNotImplemented = errors.New("method not implemented by the custom client implementation")

// LabelsClient contains the Fraud Labels methods. To mock label calls, the implementation you pass
// to [WithClientInterface] can implement LabelsClient too. [fingerprinttest.MockClient] already does.
//
// Label methods return [ErrNotImplemented] without sending a request if that implementation doesn't
// implement LabelsClient, or if the client was created with [WithFingerprintAPI].
//
// The client checks for these methods at runtime, so a mock with a missing or mistyped method still
// compiles. Add this line to your mock to catch that at compile time:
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

// labelsClient returns the custom implementation to call, or an error if the custom implementation
// doesn't support label methods. It returns nil, nil when the call should go to the API.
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

// GetLabelSubmission gets a label submission by its source ID (GET /label-submissions/{source_id}).
//
// Use it to check on a submission from [Client.SubmitBulkFraudLabels] or
// [Client.StartFraudLabelsUpload]. A submission is done once its Status is no longer
// [LabelSubmissionStatusQueued] or [LabelSubmissionStatusRunning]. Check for those two instead of
// the final statuses, since new ones may be added.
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

// SubmitEventFraudLabels submits fraud labels for one event (POST /labels).
//
// The labels are applied right away. If the API rejects them (HTTP 422), it returns an error and
// a nil result.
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

// SubmitBulkFraudLabels submits fraud labels for up to 1,000 events (POST /labels/bulk).
//
// The labels are processed in the background. Use the returned SourceID with
// [Client.GetLabelSubmission] to check on them. If the API rejects the whole submission
// (HTTP 422), it returns an error and a nil result.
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

// StartFraudLabelsUpload starts a CSV upload of fraud labels (POST /labels/upload).
//
// Upload the file with a PUT request to the returned UploadURL, sending the UploadHeaders. The file
// is processed in the background. Use the returned SourceID with [Client.GetLabelSubmission] to
// check on it.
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
// Create one with [NewListLabelSubmissionsRequest].
type ListLabelSubmissionsRequest = openapi.ApiListLabelSubmissionsRequest

// NewListLabelSubmissionsRequest creates an empty request for [Client.ListLabelSubmissions].
// Use its Status, Limit and PaginationKey methods to set filters and paging.
func NewListLabelSubmissionsRequest() ListLabelSubmissionsRequest {
	return ListLabelSubmissionsRequest{}
}

// ListLabelSubmissions lists label submissions made with [Client.SubmitBulkFraudLabels],
// [Client.StartFraudLabelsUpload] or the Dashboard (GET /label-submissions). Submissions from
// [Client.SubmitEventFraudLabels] aren't included. Listed submissions have no Errors, and no totals
// while queued or running. Use [Client.GetLabelSubmission] to get those.
//
// To get the next page, call PaginationKey on the same request with the PaginationKey from the
// result, so your filters still apply.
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
