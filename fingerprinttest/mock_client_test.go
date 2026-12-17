package fingerprinttest_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/fingerprintjs/go-sdk/fingerprinttest"
	fingerprint "github.com/fingerprintjs/go-sdk/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMockClientLabelMethods(t *testing.T) {
	ctx := context.Background()
	resp := &http.Response{StatusCode: 200}

	t.Run("GetLabelSubmission", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		want := &fingerprint.LabelSubmission{SourceID: "source-id"}
		m.SetGetLabelSubmissionResponse(want, resp, nil)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).GetLabelSubmission(ctx, "source-id")

		require.NoError(t, err)
		assert.Same(t, want, got)
		assert.Same(t, resp, gotResp)
	})

	t.Run("SubmitEventFraudLabels", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		want := &fingerprint.LabelSubmissionEventResult{SourceID: "source-id"}
		m.SetSubmitEventFraudLabelsResponse(want, resp, nil)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).
			SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{EventID: "event-id"})

		require.NoError(t, err)
		assert.Same(t, want, got)
		assert.Same(t, resp, gotResp)
	})

	t.Run("SubmitBulkFraudLabels", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		want := &fingerprint.LabelSubmissionBulkResult{SourceID: "source-id"}
		m.SetSubmitBulkFraudLabelsResponse(want, resp, nil)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).
			SubmitBulkFraudLabels(ctx, fingerprint.LabelSubmissionBulkRequest{})

		require.NoError(t, err)
		assert.Same(t, want, got)
		assert.Same(t, resp, gotResp)
	})

	t.Run("StartFraudLabelsUpload", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		want := &fingerprint.LabelSubmissionUploadDestination{SourceID: "source-id", UploadURL: "https://upload.example"}
		m.SetStartFraudLabelsUploadResponse(want, resp, nil)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).
			StartFraudLabelsUpload(ctx, fingerprint.LabelSubmissionUploadRequest{FileName: "labels.csv"})

		require.NoError(t, err)
		assert.Same(t, want, got)
		assert.Same(t, resp, gotResp)
	})

	t.Run("ListLabelSubmissions", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		want := &fingerprint.LabelSubmissionSearch{Submissions: []fingerprint.LabelSubmission{{SourceID: "source-id"}}}
		m.SetListLabelSubmissionsResponse(want, resp, nil)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).
			ListLabelSubmissions(ctx, fingerprint.NewListLabelSubmissionsRequest())

		require.NoError(t, err)
		assert.Same(t, want, got)
		assert.Same(t, resp, gotResp)
	})

	t.Run("returns the configured error", func(t *testing.T) {
		m := fingerprinttest.NewMockClient(t)
		m.SetSubmitEventFraudLabelsResponse(nil, nil, assert.AnError)

		got, gotResp, err := fingerprint.New(fingerprint.WithClientInterface(m)).
			SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{})

		assert.ErrorIs(t, err, assert.AnError)
		assert.Nil(t, got)
		assert.Nil(t, gotResp)
	})
}

// TestMockClientNilReturns checks that a mock set up with .Return(nil, ..., err) returns the error
// instead of panicking.
func TestMockClientNilReturns(t *testing.T) {
	ctx := context.Background()
	wantErr := errors.New("mock error")

	tests := []struct {
		method string
		args   []interface{}
		ret    []interface{}
		call   func(m *fingerprinttest.MockClient) error
	}{
		{"GetEvent", []interface{}{mock.Anything, mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.GetEvent(ctx, "event-id")
			return err
		}},
		{"SearchEvents", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.SearchEvents(ctx, fingerprint.SearchEventRequest{})
			return err
		}},
		{"UpdateEvent", []interface{}{mock.Anything, mock.Anything, mock.Anything}, []interface{}{nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, err := m.UpdateEvent(ctx, "event-id", fingerprint.EventUpdate{})
			return err
		}},
		{"DeleteVisitorData", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, err := m.DeleteVisitorData(ctx, "visitor-id")
			return err
		}},
		{"GetLabelSubmission", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.GetLabelSubmission(ctx, "source-id")
			return err
		}},
		{"SubmitEventFraudLabels", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{})
			return err
		}},
		{"SubmitBulkFraudLabels", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.SubmitBulkFraudLabels(ctx, fingerprint.LabelSubmissionBulkRequest{})
			return err
		}},
		{"StartFraudLabelsUpload", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.StartFraudLabelsUpload(ctx, fingerprint.LabelSubmissionUploadRequest{})
			return err
		}},
		{"ListLabelSubmissions", []interface{}{mock.Anything, mock.Anything}, []interface{}{nil, nil, wantErr}, func(m *fingerprinttest.MockClient) error {
			_, _, err := m.ListLabelSubmissions(ctx, fingerprint.ListLabelSubmissionsRequest{})
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.method, func(t *testing.T) {
			m := fingerprinttest.NewMockClient(t)
			m.On(tt.method, tt.args...).Return(tt.ret...)

			assert.NotPanics(t, func() {
				assert.Equal(t, wantErr, tt.call(m))
			})
		})
	}
}
