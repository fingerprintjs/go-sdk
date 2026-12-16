package fingerprinttest

import (
	"context"
	"net/http"

	fingerprint "github.com/fingerprintjs/go-sdk/v8"
	"github.com/stretchr/testify/mock"
)

// MockClient is a testify/mock-based implementation of fingerprint.ClientInterface and
// fingerprint.LabelsClient.
// Use NewMockClient to create an instance. It registers automatic assertion of
// expected calls at test teardown.
type MockClient struct {
	mock.Mock
}

// NewMockClient creates a MockClient and registers cleanup to assert all expected
// calls were made when the test ends.
func NewMockClient(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockClient {
	m := &MockClient{}
	m.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

// compile-time check that MockClient satisfies fingerprint.ClientInterface and fingerprint.LabelsClient
var _ fingerprint.ClientInterface = (*MockClient)(nil)
var _ fingerprint.LabelsClient = (*MockClient)(nil)

// GetLabelSubmission implements fingerprint.LabelsClient.
func (m *MockClient) GetLabelSubmission(ctx context.Context, sourceID string) (*fingerprint.LabelSubmission, *http.Response, error) {
	args := m.Called(ctx, sourceID)
	result := args.Get(0).(*fingerprint.LabelSubmission)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// SubmitEventFraudLabels implements fingerprint.LabelsClient.
func (m *MockClient) SubmitEventFraudLabels(ctx context.Context, req fingerprint.LabelSubmissionEventRequest) (*fingerprint.LabelSubmissionEventResult, *http.Response, error) {
	args := m.Called(ctx, req)
	result := args.Get(0).(*fingerprint.LabelSubmissionEventResult)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// SubmitBulkFraudLabels implements fingerprint.LabelsClient.
func (m *MockClient) SubmitBulkFraudLabels(ctx context.Context, req fingerprint.LabelSubmissionBulkRequest) (*fingerprint.LabelSubmissionBulkResult, *http.Response, error) {
	args := m.Called(ctx, req)
	result := args.Get(0).(*fingerprint.LabelSubmissionBulkResult)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// StartFraudLabelsUpload implements fingerprint.LabelsClient.
func (m *MockClient) StartFraudLabelsUpload(ctx context.Context, req fingerprint.LabelSubmissionUploadRequest) (*fingerprint.LabelSubmissionUploadDestination, *http.Response, error) {
	args := m.Called(ctx, req)
	result := args.Get(0).(*fingerprint.LabelSubmissionUploadDestination)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// ListLabelSubmissions implements fingerprint.LabelsClient.
func (m *MockClient) ListLabelSubmissions(ctx context.Context, req fingerprint.ListLabelSubmissionsRequest) (*fingerprint.LabelSubmissionSearch, *http.Response, error) {
	args := m.Called(ctx, req)
	result := args.Get(0).(*fingerprint.LabelSubmissionSearch)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// GetEvent implements fingerprint.ClientInterface.
func (m *MockClient) GetEvent(ctx context.Context, eventID string, opts ...fingerprint.GetEventOption) (*fingerprint.Event, *http.Response, error) {
	args := m.Called(ctx, eventID, opts)
	event := args.Get(0).(*fingerprint.Event)
	resp := args.Get(1).(*http.Response)
	return event, resp, args.Error(2)
}

// SearchEvents implements fingerprint.ClientInterface.
func (m *MockClient) SearchEvents(ctx context.Context, req fingerprint.SearchEventRequest) (*fingerprint.EventSearch, *http.Response, error) {
	args := m.Called(ctx, req)
	result := args.Get(0).(*fingerprint.EventSearch)
	resp := args.Get(1).(*http.Response)
	return result, resp, args.Error(2)
}

// UpdateEvent implements fingerprint.ClientInterface.
func (m *MockClient) UpdateEvent(ctx context.Context, eventId string, eventUpdateReq fingerprint.EventUpdate) (*http.Response, error) {
	args := m.Called(ctx, eventId, eventUpdateReq)
	resp := args.Get(0).(*http.Response)
	return resp, args.Error(1)
}

// DeleteVisitorData implements fingerprint.ClientInterface.
func (m *MockClient) DeleteVisitorData(ctx context.Context, visitorId string) (*http.Response, error) {
	args := m.Called(ctx, visitorId)
	resp := args.Get(0).(*http.Response)
	return resp, args.Error(1)
}

// SetGetEventResponse configures the mock to return the given values for any GetEvent call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetGetEventResponse(event *fingerprint.Event, resp *http.Response, err error) *mock.Call {
	return m.On("GetEvent", mock.Anything, mock.Anything, mock.Anything).Return(event, resp, err)
}

// SetSearchEventsResponse configures the mock to return the given values for any SearchEvents call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetSearchEventsResponse(result *fingerprint.EventSearch, resp *http.Response, err error) *mock.Call {
	return m.On("SearchEvents", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetUpdateEventResponse configures the mock to return the given values for any UpdateEvent call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetUpdateEventResponse(resp *http.Response, err error) *mock.Call {
	return m.On("UpdateEvent", mock.Anything, mock.Anything, mock.Anything).Return(resp, err)
}

// SetGetLabelSubmissionResponse configures the mock to return the given values for any GetLabelSubmission call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetGetLabelSubmissionResponse(result *fingerprint.LabelSubmission, resp *http.Response, err error) *mock.Call {
	return m.On("GetLabelSubmission", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetSubmitEventFraudLabelsResponse configures the mock to return the given values for any SubmitEventFraudLabels call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetSubmitEventFraudLabelsResponse(result *fingerprint.LabelSubmissionEventResult, resp *http.Response, err error) *mock.Call {
	return m.On("SubmitEventFraudLabels", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetSubmitBulkFraudLabelsResponse configures the mock to return the given values for any SubmitBulkFraudLabels call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetSubmitBulkFraudLabelsResponse(result *fingerprint.LabelSubmissionBulkResult, resp *http.Response, err error) *mock.Call {
	return m.On("SubmitBulkFraudLabels", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetStartFraudLabelsUploadResponse configures the mock to return the given values for any StartFraudLabelsUpload call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetStartFraudLabelsUploadResponse(result *fingerprint.LabelSubmissionUploadDestination, resp *http.Response, err error) *mock.Call {
	return m.On("StartFraudLabelsUpload", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetListLabelSubmissionsResponse configures the mock to return the given values for any ListLabelSubmissions call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetListLabelSubmissionsResponse(result *fingerprint.LabelSubmissionSearch, resp *http.Response, err error) *mock.Call {
	return m.On("ListLabelSubmissions", mock.Anything, mock.Anything).Return(result, resp, err)
}

// SetDeleteVisitorDataResponse configures the mock to return the given values for any DeleteVisitorData call.
// Returns the underlying *mock.Call for optional chaining (.Once(), .Times(n), etc.).
func (m *MockClient) SetDeleteVisitorDataResponse(resp *http.Response, err error) *mock.Call {
	return m.On("DeleteVisitorData", mock.Anything, mock.Anything).Return(resp, err)
}
