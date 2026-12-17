package fingerprint_test

import (
	"context"
	"net/http"
	"time"

	fingerprint "github.com/fingerprintjs/go-sdk/v8"
	"github.com/fingerprintjs/go-sdk/v8/internal/openapi"
)

func ExampleWithAPIKey() {
	_ = fingerprint.New(fingerprint.WithAPIKey("SECRET_API_KEY"))
}

func ExampleWithHTTPClient() {
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}

	_ = fingerprint.New(fingerprint.WithHTTPClient(httpClient))
}

func ExampleWithRegion() {
	// For EU
	_ = fingerprint.New(fingerprint.WithRegion(fingerprint.RegionEU))

	// For Asia
	_ = fingerprint.New(fingerprint.WithRegion(fingerprint.RegionAsia))
}

func ExampleWithDebug() {
	_ = fingerprint.New(fingerprint.WithDebug(true))
}

func ExampleWithBaseURL() {
	_ = fingerprint.New(fingerprint.WithBaseURL("https://example.com"))
}

type clientInterfaceImpl struct{}

func (c clientInterfaceImpl) GetEvent(ctx context.Context, eventID string, opts ...fingerprint.GetEventOption) (*fingerprint.Event, *http.Response, error) {
	return nil, nil, nil
}

func (c clientInterfaceImpl) SearchEvents(ctx context.Context, req fingerprint.SearchEventRequest) (*fingerprint.EventSearch, *http.Response, error) {
	return nil, nil, nil
}

func (c clientInterfaceImpl) UpdateEvent(ctx context.Context, eventId string, eventUpdateReq fingerprint.EventUpdate) (*http.Response, error) {
	return nil, nil
}

func (c clientInterfaceImpl) DeleteVisitorData(ctx context.Context, visitorId string) (*http.Response, error) {
	return nil, nil
}

type myMockWithLabels struct {
	clientInterfaceImpl
}

// Implement fingerprint.LabelsClient to mock label calls. This line catches a missing or mistyped
// method at compile time.
var _ fingerprint.LabelsClient = (*myMockWithLabels)(nil)

func (m *myMockWithLabels) GetLabelSubmission(ctx context.Context, id string) (*fingerprint.LabelSubmission, *http.Response, error) {
	return &fingerprint.LabelSubmission{SourceID: id}, &http.Response{StatusCode: 200}, nil
}

func (m *myMockWithLabels) SubmitEventFraudLabels(ctx context.Context, req fingerprint.LabelSubmissionEventRequest) (*fingerprint.LabelSubmissionEventResult, *http.Response, error) {
	return &fingerprint.LabelSubmissionEventResult{EventID: req.EventID}, &http.Response{StatusCode: 200}, nil
}

func (m *myMockWithLabels) SubmitBulkFraudLabels(ctx context.Context, req fingerprint.LabelSubmissionBulkRequest) (*fingerprint.LabelSubmissionBulkResult, *http.Response, error) {
	return &fingerprint.LabelSubmissionBulkResult{}, &http.Response{StatusCode: 202}, nil
}

func (m *myMockWithLabels) StartFraudLabelsUpload(ctx context.Context, req fingerprint.LabelSubmissionUploadRequest) (*fingerprint.LabelSubmissionUploadDestination, *http.Response, error) {
	return &fingerprint.LabelSubmissionUploadDestination{}, &http.Response{StatusCode: 200}, nil
}

func (m *myMockWithLabels) ListLabelSubmissions(ctx context.Context, req fingerprint.ListLabelSubmissionsRequest) (*fingerprint.LabelSubmissionSearch, *http.Response, error) {
	return &fingerprint.LabelSubmissionSearch{}, &http.Response{StatusCode: 200}, nil
}

func ExampleWithClientInterface() {
	_ = fingerprint.New(fingerprint.WithClientInterface(&myMockWithLabels{}))
}

type FingerprintApiImpl struct{}

func (f FingerprintApiImpl) DeleteVisitorData(visitorID string) openapi.ApiDeleteVisitorDataRequest {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) DeleteVisitorDataExecute(ctx context.Context, r openapi.ApiDeleteVisitorDataRequest) (*http.Response, error) {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) GetEvent(eventID string) openapi.ApiGetEventRequest {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) GetEventExecute(ctx context.Context, r openapi.ApiGetEventRequest) (*openapi.Event, *http.Response, error) {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) SearchEvents() openapi.ApiSearchEventsRequest {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) SearchEventsExecute(ctx context.Context, r openapi.ApiSearchEventsRequest) (*openapi.EventSearch, *http.Response, error) {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) UpdateEvent(eventID string) openapi.ApiUpdateEventRequest {
	//TODO implement me
	panic("implement me")
}

func (f FingerprintApiImpl) UpdateEventExecute(ctx context.Context, r openapi.ApiUpdateEventRequest) (*http.Response, error) {
	//TODO implement me
	panic("implement me")
}

func ExampleWithFingerprintAPI() {
	_ = fingerprint.New(fingerprint.WithFingerprintAPI(FingerprintApiImpl{}))
}
