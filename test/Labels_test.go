package test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	fingerprint "github.com/fingerprintjs/go-sdk/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// customerClientInterface implements only ClientInterface, like a customer mock written before
// the label methods were added.
type customerClientInterface struct{}

func (customerClientInterface) GetEvent(context.Context, string, ...fingerprint.GetEventOption) (*fingerprint.Event, *http.Response, error) {
	return &fingerprint.Event{}, &http.Response{StatusCode: 200}, nil
}

func (customerClientInterface) SearchEvents(context.Context, fingerprint.SearchEventRequest) (*fingerprint.EventSearch, *http.Response, error) {
	return &fingerprint.EventSearch{}, &http.Response{StatusCode: 200}, nil
}

func (customerClientInterface) UpdateEvent(context.Context, string, fingerprint.EventUpdate) (*http.Response, error) {
	return &http.Response{StatusCode: 200}, nil
}

func (customerClientInterface) DeleteVisitorData(context.Context, string) (*http.Response, error) {
	return &http.Response{StatusCode: 200}, nil
}

// customerClientInterfaceWithLabels also implements LabelsClient. If got is set, each label method
// saves its request there.
type customerClientInterfaceWithLabels struct {
	customerClientInterface
	got *any
}

var _ fingerprint.LabelsClient = customerClientInterfaceWithLabels{}

func (m customerClientInterfaceWithLabels) record(req any) {
	if m.got != nil {
		*m.got = req
	}
}

func (m customerClientInterfaceWithLabels) GetLabelSubmission(_ context.Context, sourceID string) (*fingerprint.LabelSubmission, *http.Response, error) {
	m.record(sourceID)
	return &fingerprint.LabelSubmission{SourceID: sourceID}, &http.Response{StatusCode: 200}, nil
}

func (m customerClientInterfaceWithLabels) SubmitEventFraudLabels(_ context.Context, req fingerprint.LabelSubmissionEventRequest) (*fingerprint.LabelSubmissionEventResult, *http.Response, error) {
	m.record(req)
	return &fingerprint.LabelSubmissionEventResult{SourceID: "mock-event"}, &http.Response{StatusCode: 200}, nil
}

func (m customerClientInterfaceWithLabels) SubmitBulkFraudLabels(_ context.Context, req fingerprint.LabelSubmissionBulkRequest) (*fingerprint.LabelSubmissionBulkResult, *http.Response, error) {
	m.record(req)
	return &fingerprint.LabelSubmissionBulkResult{SourceID: "mock-bulk"}, &http.Response{StatusCode: 202}, nil
}

func (m customerClientInterfaceWithLabels) StartFraudLabelsUpload(_ context.Context, req fingerprint.LabelSubmissionUploadRequest) (*fingerprint.LabelSubmissionUploadDestination, *http.Response, error) {
	m.record(req)
	return &fingerprint.LabelSubmissionUploadDestination{SourceID: "mock-upload"}, &http.Response{StatusCode: 200}, nil
}

func (m customerClientInterfaceWithLabels) ListLabelSubmissions(_ context.Context, req fingerprint.ListLabelSubmissionsRequest) (*fingerprint.LabelSubmissionSearch, *http.Response, error) {
	m.record(req)
	return &fingerprint.LabelSubmissionSearch{Submissions: []fingerprint.LabelSubmission{{SourceID: "mock-list"}}}, &http.Response{StatusCode: 200}, nil
}

// labelCall runs one label method, so each routing case can cover every method.
type labelCall struct {
	name string
	// req is the request the method passes to a LabelsClient implementation.
	req  any
	call func(c *fingerprint.Client) (any, *http.Response, error)
	// sourceID gets the SourceID from the method's result.
	sourceID func(result any) string
	// mockSourceID is the SourceID customerClientInterfaceWithLabels returns for this method.
	mockSourceID string
}

func newLabelCalls() []labelCall {
	eventReq := fingerprint.LabelSubmissionEventRequest{EventID: "event-id"}
	bulkReq := fingerprint.LabelSubmissionBulkRequest{Events: []fingerprint.LabelSubmissionBulkEvent{{EventID: "event-id"}}}
	uploadReq := fingerprint.LabelSubmissionUploadRequest{FileName: "labels.csv"}
	listReq := fingerprint.NewListLabelSubmissionsRequest().Limit(2)

	return []labelCall{
		{
			name: "GetLabelSubmission",
			req:  "source-id",
			call: func(c *fingerprint.Client) (any, *http.Response, error) {
				return c.GetLabelSubmission(context.Background(), "source-id")
			},
			sourceID:     func(r any) string { return r.(*fingerprint.LabelSubmission).SourceID },
			mockSourceID: "source-id",
		},
		{
			name: "SubmitEventFraudLabels",
			req:  eventReq,
			call: func(c *fingerprint.Client) (any, *http.Response, error) {
				return c.SubmitEventFraudLabels(context.Background(), eventReq)
			},
			sourceID:     func(r any) string { return r.(*fingerprint.LabelSubmissionEventResult).SourceID },
			mockSourceID: "mock-event",
		},
		{
			name: "SubmitBulkFraudLabels",
			req:  bulkReq,
			call: func(c *fingerprint.Client) (any, *http.Response, error) {
				return c.SubmitBulkFraudLabels(context.Background(), bulkReq)
			},
			sourceID:     func(r any) string { return r.(*fingerprint.LabelSubmissionBulkResult).SourceID },
			mockSourceID: "mock-bulk",
		},
		{
			name: "StartFraudLabelsUpload",
			req:  uploadReq,
			call: func(c *fingerprint.Client) (any, *http.Response, error) {
				return c.StartFraudLabelsUpload(context.Background(), uploadReq)
			},
			sourceID:     func(r any) string { return r.(*fingerprint.LabelSubmissionUploadDestination).SourceID },
			mockSourceID: "mock-upload",
		},
		{
			name: "ListLabelSubmissions",
			req:  listReq,
			call: func(c *fingerprint.Client) (any, *http.Response, error) {
				return c.ListLabelSubmissions(context.Background(), listReq)
			},
			sourceID:     func(r any) string { return r.(*fingerprint.LabelSubmissionSearch).Submissions[0].SourceID },
			mockSourceID: "mock-list",
		},
	}
}

func TestLabelMethodsRouting(t *testing.T) {
	for _, lc := range newLabelCalls() {
		t.Run(lc.name, func(t *testing.T) {
			t.Run("ClientInterface without LabelsClient returns ErrNotImplemented without calling the API", func(t *testing.T) {
				client := fingerprint.New(
					fingerprint.WithAPIKey("api_key"),
					noNetwork(t),
					fingerprint.WithClientInterface(customerClientInterface{}),
				)

				result, res, err := lc.call(client)

				assert.ErrorIs(t, err, fingerprint.ErrNotImplemented)
				assert.Nil(t, result)
				assert.Nil(t, res)
			})

			t.Run("ClientInterface with LabelsClient receives the call", func(t *testing.T) {
				var got any
				client := fingerprint.New(
					fingerprint.WithAPIKey("api_key"),
					noNetwork(t),
					fingerprint.WithClientInterface(customerClientInterfaceWithLabels{got: &got}),
				)

				result, res, err := lc.call(client)

				require.NoError(t, err)
				assert.Equal(t, lc.req, got)
				assert.NotNil(t, res)
				assert.Equal(t, lc.mockSourceID, lc.sourceID(result))
			})

			t.Run("WithFingerprintAPI returns ErrNotImplemented without calling the API", func(t *testing.T) {
				client := fingerprint.New(
					fingerprint.WithAPIKey("api_key"),
					noNetwork(t),
					//nolint:staticcheck // intentionally exercises the deprecated option to verify backward compatibility
					fingerprint.WithFingerprintAPI(customerFingerprintAPI{}),
				)

				var result any
				var res *http.Response
				var err error
				require.NotPanics(t, func() { result, res, err = lc.call(client) })

				assert.ErrorIs(t, err, fingerprint.ErrNotImplemented)
				assert.Nil(t, result)
				assert.Nil(t, res)
			})
		})
	}
}

// labelAPIServer checks the request and responds with a fixture from test/mocks. If wantBody is
// set, the request must send that file's JSON with Content-Type: application/json.
func labelAPIServer(t *testing.T, method, path, wantBody string, status int, responseFixture string, checkQuery func(url.Values)) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, method, r.Method)
		assert.Equal(t, path, r.URL.Path)
		assertAuthorizationHeader(t, r, "api_key")
		assert.Equal(t, fmt.Sprintf("fingerprint-pro-server-go-sdk/%s", fingerprint.Version), r.URL.Query().Get("ii"))

		if wantBody != "" {
			assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
			body, err := io.ReadAll(r.Body)
			assert.NoError(t, err)
			want, err := os.ReadFile(wantBody)
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(body))
		}
		if checkQuery != nil {
			checkQuery(r.URL.Query())
		}

		body, err := os.ReadFile(responseFixture)
		require.NoError(t, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(ts.Close)
	return ts
}

func readFixture[T any](t *testing.T, path string) T {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var v T
	require.NoError(t, json.Unmarshal(data, &v))
	return v
}

func labelAPIClient(ts *httptest.Server) *fingerprint.Client {
	return fingerprint.New(fingerprint.WithAPIKey("api_key"), fingerprint.WithBaseURL(ts.URL))
}

func TestLabelOperationsHTTP(t *testing.T) {
	ctx := context.Background()
	featureNotEnabled := readFixture[fingerprint.ErrorResponse](t, "mocks/errors/403_feature_not_enabled.json")

	t.Run("SubmitEventFraudLabels", func(t *testing.T) {
		req := readFixture[fingerprint.LabelSubmissionEventRequest](t, "mocks/labels/labels.json")

		t.Run("decodes the result", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels", "mocks/labels/labels.json", 200, "mocks/labels/labels_200.json", nil)

			result, res, err := labelAPIClient(ts).SubmitEventFraudLabels(ctx, req)

			require.NoError(t, err)
			assert.Equal(t, 200, res.StatusCode)
			assert.Equal(t, "1786370416667.4gsLK5", result.SourceID)
			assert.Equal(t, "1735401600000.AbCdEf", result.EventID)
			assert.Equal(t, "applied", string(result.Status))
		})

		t.Run("403 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels", "mocks/labels/labels.json", 403, "mocks/errors/403_feature_not_enabled.json", nil)

			result, res, err := labelAPIClient(ts).SubmitEventFraudLabels(ctx, req)

			assert.Nil(t, result)
			assertErrorResponse(t, 403, featureNotEnabled, res, err)
		})
	})

	t.Run("SubmitBulkFraudLabels", func(t *testing.T) {
		req := readFixture[fingerprint.LabelSubmissionBulkRequest](t, "mocks/labels/bulk.json")

		t.Run("decodes the result", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels/bulk", "mocks/labels/bulk.json", 202, "mocks/labels/bulk_202.json", nil)

			result, res, err := labelAPIClient(ts).SubmitBulkFraudLabels(ctx, req)

			require.NoError(t, err)
			assert.Equal(t, 202, res.StatusCode)
			assert.Equal(t, "1786370416667.4gsLK5", result.SourceID)
			assert.Equal(t, "queued", string(result.Status))
		})

		t.Run("403 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels/bulk", "mocks/labels/bulk.json", 403, "mocks/errors/403_feature_not_enabled.json", nil)

			result, res, err := labelAPIClient(ts).SubmitBulkFraudLabels(ctx, req)

			assert.Nil(t, result)
			assertErrorResponse(t, 403, featureNotEnabled, res, err)
		})
	})

	t.Run("StartFraudLabelsUpload", func(t *testing.T) {
		req := readFixture[fingerprint.LabelSubmissionUploadRequest](t, "mocks/labels/upload.json")

		t.Run("decodes the result", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels/upload", "mocks/labels/upload.json", 200, "mocks/labels/upload_200.json", nil)

			result, res, err := labelAPIClient(ts).StartFraudLabelsUpload(ctx, req)

			require.NoError(t, err)
			assert.Equal(t, 200, res.StatusCode)
			assert.Equal(t, "1788461189161.aUfIb0", result.SourceID)
			assert.Contains(t, result.UploadURL, "https://fraud-labels-ingest.s3.amazonaws.com/uploads/")
			assert.Equal(t, []string{"*"}, result.UploadHeaders["If-None-Match"])
		})

		t.Run("403 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodPost, "/labels/upload", "mocks/labels/upload.json", 403, "mocks/errors/403_feature_not_enabled.json", nil)

			result, res, err := labelAPIClient(ts).StartFraudLabelsUpload(ctx, req)

			assert.Nil(t, result)
			assertErrorResponse(t, 403, featureNotEnabled, res, err)
		})
	})

	t.Run("ListLabelSubmissions", func(t *testing.T) {
		t.Run("sends repeated status params and decodes the result", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodGet, "/label-submissions", "", 200, "mocks/labels/label_submissions_200.json", func(q url.Values) {
				assert.Equal(t, []string{"queued", "running"}, q["status"])
				assert.Equal(t, "2", q.Get("limit"))
				assert.Equal(t, "k", q.Get("pagination_key"))
			})
			req := fingerprint.NewListLabelSubmissionsRequest().
				Status([]fingerprint.LabelSubmissionStatus{fingerprint.LabelSubmissionStatusQueued, fingerprint.LabelSubmissionStatusRunning}).
				Limit(2).
				PaginationKey("k")

			result, res, err := labelAPIClient(ts).ListLabelSubmissions(ctx, req)

			require.NoError(t, err)
			assert.Equal(t, 200, res.StatusCode)
			require.Len(t, result.Submissions, 2)
			assert.Equal(t, "1786370416667.4gsLK5", result.Submissions[0].SourceID)
			assert.Equal(t, fingerprint.LabelSubmissionStatusRunning, result.Submissions[1].Status)
			require.NotNil(t, result.PaginationKey)
			assert.Equal(t, "MTc4NjM3MDQwOTIxMDoxNzg2MzcwNDA5MjEwLm1RN3ZSdA", *result.PaginationKey)
		})

		t.Run("403 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodGet, "/label-submissions", "", 403, "mocks/errors/403_feature_not_enabled.json", nil)

			result, res, err := labelAPIClient(ts).ListLabelSubmissions(ctx, fingerprint.NewListLabelSubmissionsRequest())

			assert.Nil(t, result)
			assertErrorResponse(t, 403, featureNotEnabled, res, err)
		})
	})

	t.Run("GetLabelSubmission", func(t *testing.T) {
		t.Run("decodes the result", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodGet, "/label-submissions/1786370416667.4gsLK5", "", 200, "mocks/labels/label_submission_200.json", nil)

			result, res, err := labelAPIClient(ts).GetLabelSubmission(ctx, "1786370416667.4gsLK5")

			require.NoError(t, err)
			assert.Equal(t, 200, res.StatusCode)
			assert.Equal(t, "1786370416667.4gsLK5", result.SourceID)
			assert.Equal(t, fingerprint.LabelSubmissionStatusCompleted, result.Status)
		})

		t.Run("decodes the expired status", func(t *testing.T) {
			body := readFixture[map[string]any](t, "mocks/labels/label_submission_200.json")
			body["status"] = "expired"
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(body)
			}))
			t.Cleanup(ts.Close)

			result, _, err := labelAPIClient(ts).GetLabelSubmission(ctx, "1786370416667.4gsLK5")

			require.NoError(t, err)
			assert.Equal(t, fingerprint.LabelSubmissionStatusExpired, result.Status)
		})

		t.Run("404 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodGet, "/label-submissions/unknown", "", 404, "mocks/errors/404_label_submission_not_found.json", nil)

			result, res, err := labelAPIClient(ts).GetLabelSubmission(ctx, "unknown")

			assert.Nil(t, result)
			assertErrorResponse(t, 404, readFixture[fingerprint.ErrorResponse](t, "mocks/errors/404_label_submission_not_found.json"), res, err)
		})

		t.Run("403 unwraps through AsErrorResponse", func(t *testing.T) {
			ts := labelAPIServer(t, http.MethodGet, "/label-submissions/1786370416667.4gsLK5", "", 403, "mocks/errors/403_feature_not_enabled.json", nil)

			result, res, err := labelAPIClient(ts).GetLabelSubmission(ctx, "1786370416667.4gsLK5")

			assert.Nil(t, result)
			assertErrorResponse(t, 403, featureNotEnabled, res, err)
		})
	})
}

// TestLabelErrorResponses covers the other error statuses the schema lists for label methods.
func TestLabelErrorResponses(t *testing.T) {
	ctx := context.Background()
	call := map[string]func(c *fingerprint.Client) (*http.Response, error){
		"SubmitEventFraudLabels": func(c *fingerprint.Client) (*http.Response, error) {
			_, res, err := c.SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{})
			return res, err
		},
		"SubmitBulkFraudLabels": func(c *fingerprint.Client) (*http.Response, error) {
			_, res, err := c.SubmitBulkFraudLabels(ctx, fingerprint.LabelSubmissionBulkRequest{})
			return res, err
		},
		"StartFraudLabelsUpload": func(c *fingerprint.Client) (*http.Response, error) {
			_, res, err := c.StartFraudLabelsUpload(ctx, fingerprint.LabelSubmissionUploadRequest{})
			return res, err
		},
		"ListLabelSubmissions": func(c *fingerprint.Client) (*http.Response, error) {
			_, res, err := c.ListLabelSubmissions(ctx, fingerprint.NewListLabelSubmissionsRequest())
			return res, err
		},
		"GetLabelSubmission": func(c *fingerprint.Client) (*http.Response, error) {
			_, res, err := c.GetLabelSubmission(ctx, "source-id")
			return res, err
		},
	}
	cases := []struct {
		method, httpMethod, path string
		status                   int
		fixture                  string
	}{
		{"SubmitEventFraudLabels", http.MethodPost, "/labels", 400, "400_request_body_invalid"},
		{"SubmitEventFraudLabels", http.MethodPost, "/labels", 413, "413_payload_too_large"},
		{"SubmitEventFraudLabels", http.MethodPost, "/labels", 429, "429_too_many_requests"},
		{"SubmitEventFraudLabels", http.MethodPost, "/labels", 500, "500_internal_server_error"},
		{"SubmitEventFraudLabels", http.MethodPost, "/labels", 503, "503_service_unavailable"},
		{"SubmitBulkFraudLabels", http.MethodPost, "/labels/bulk", 400, "400_request_body_invalid"},
		{"SubmitBulkFraudLabels", http.MethodPost, "/labels/bulk", 413, "413_payload_too_large"},
		{"SubmitBulkFraudLabels", http.MethodPost, "/labels/bulk", 429, "429_too_many_requests"},
		{"SubmitBulkFraudLabels", http.MethodPost, "/labels/bulk", 500, "500_internal_server_error"},
		{"StartFraudLabelsUpload", http.MethodPost, "/labels/upload", 400, "400_request_body_invalid"},
		{"StartFraudLabelsUpload", http.MethodPost, "/labels/upload", 413, "413_payload_too_large"},
		{"StartFraudLabelsUpload", http.MethodPost, "/labels/upload", 429, "429_too_many_requests"},
		{"StartFraudLabelsUpload", http.MethodPost, "/labels/upload", 500, "500_internal_server_error"},
		{"ListLabelSubmissions", http.MethodGet, "/label-submissions", 400, "400_label_submission_status_invalid"},
		{"ListLabelSubmissions", http.MethodGet, "/label-submissions", 429, "429_too_many_requests"},
		{"ListLabelSubmissions", http.MethodGet, "/label-submissions", 500, "500_internal_server_error"},
		{"GetLabelSubmission", http.MethodGet, "/label-submissions/source-id", 429, "429_too_many_requests"},
		{"GetLabelSubmission", http.MethodGet, "/label-submissions/source-id", 500, "500_internal_server_error"},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s %d", tc.method, tc.status), func(t *testing.T) {
			fixture := "mocks/errors/" + tc.fixture + ".json"
			ts := labelAPIServer(t, tc.httpMethod, tc.path, "", tc.status, fixture, nil)

			res, err := call[tc.method](labelAPIClient(ts))

			assertErrorResponse(t, tc.status, readFixture[fingerprint.ErrorResponse](t, fixture), res, err)
		})
	}
}

// TestLabelRejections checks that a 422 is an error with no result, and that its body unwraps
// through AsLabelSubmissionRejectedError and, as a plain error response, through AsErrorResponse.
func TestLabelRejections(t *testing.T) {
	ctx := context.Background()

	assertRejection := func(t *testing.T, fixture string, res *http.Response, err error) {
		t.Helper()
		require.Error(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 422, res.StatusCode)

		want := readFixture[fingerprint.LabelSubmissionRejectedError](t, fixture)
		rejection, ok := fingerprint.AsLabelSubmissionRejectedError(err)
		require.True(t, ok, "AsLabelSubmissionRejectedError")
		assert.Equal(t, fingerprint.ErrorCodeLabelSubmissionRejected, rejection.Error.Code)
		assert.Equal(t, "1786370416667.4gsLK5", rejection.SourceID)
		assert.Equal(t, want, *rejection)

		errResp, ok := fingerprint.AsErrorResponse(err)
		require.True(t, ok, "AsErrorResponse")
		assert.Equal(t, fingerprint.ErrorCodeLabelSubmissionRejected, errResp.Error.Code)
		assert.Equal(t, want.Error, errResp.Error)
	}

	t.Run("SubmitEventFraudLabels", func(t *testing.T) {
		fixture := "mocks/labels/labels_422_rejected.json"
		ts := labelAPIServer(t, http.MethodPost, "/labels", "", 422, fixture, nil)

		result, res, err := labelAPIClient(ts).SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{})

		assert.Nil(t, result)
		assertRejection(t, fixture, res, err)
		rejection, _ := fingerprint.AsLabelSubmissionRejectedError(err)
		require.NotNil(t, rejection)
		reasons := rejection.LabelSubmissionErrors["1735401600000.AbCdEf"]
		require.Len(t, reasons, 1)
		assert.Equal(t, "event_too_old", string(reasons[0].Code))
	})

	t.Run("SubmitBulkFraudLabels", func(t *testing.T) {
		fixture := "mocks/labels/bulk_422_rejected.json"
		ts := labelAPIServer(t, http.MethodPost, "/labels/bulk", "", 422, fixture, nil)

		result, res, err := labelAPIClient(ts).SubmitBulkFraudLabels(ctx, fingerprint.LabelSubmissionBulkRequest{})

		assert.Nil(t, result)
		assertRejection(t, fixture, res, err)
		rejection, _ := fingerprint.AsLabelSubmissionRejectedError(err)
		require.NotNil(t, rejection)
		assert.Len(t, rejection.LabelSubmissionErrors, 2)
		reasons := rejection.LabelSubmissionErrors["1786370410000.Zq8RtY"]
		require.Len(t, reasons, 1)
		assert.Equal(t, "duplicate_event_id", string(reasons[0].Code))
	})

	unrecognised := func(t *testing.T) *httptest.Server {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"foo":1}`))
		}))
		t.Cleanup(ts.Close)
		return ts
	}
	assertNoHelperUnwraps := func(t *testing.T, err error) {
		t.Helper()
		require.Error(t, err)
		_, ok := fingerprint.AsLabelSubmissionRejectedError(err)
		assert.False(t, ok, "AsLabelSubmissionRejectedError")
		_, ok = fingerprint.AsErrorResponse(err)
		assert.False(t, ok, "AsErrorResponse")
	}

	t.Run("SubmitEventFraudLabels with an unrecognised 422 body", func(t *testing.T) {
		result, _, err := labelAPIClient(unrecognised(t)).SubmitEventFraudLabels(ctx, fingerprint.LabelSubmissionEventRequest{})

		assert.Nil(t, result)
		assertNoHelperUnwraps(t, err)
	})

	t.Run("SubmitBulkFraudLabels with an unrecognised 422 body", func(t *testing.T) {
		result, _, err := labelAPIClient(unrecognised(t)).SubmitBulkFraudLabels(ctx, fingerprint.LabelSubmissionBulkRequest{})

		assert.Nil(t, result)
		assertNoHelperUnwraps(t, err)
	})
}
