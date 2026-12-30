package fingerprint_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	fingerprint "github.com/fingerprintjs/go-sdk/v8"
)

func ExampleAsErrorResponse() {
	client := fingerprint.New(fingerprint.WithAPIKey("SECRET_API_KEY"))

	_, _, err := client.GetEvent(context.TODO(), "invalid_event_id")

	if fpErr, ok := fingerprint.AsErrorResponse(err); ok {
		switch fpErr.Error.Code {
		case fingerprint.ErrorCodeEventNotFound:
			fmt.Println("event not found")
		}
	}

}

func ExampleErrInvalidArgument() {
	client := fingerprint.New(fingerprint.WithAPIKey("SECRET_API_KEY"))

	_, _, err := client.GetEvent(context.TODO(), "..")

	if errors.Is(err, fingerprint.ErrInvalidArgument) {
		fmt.Println("invalid event ID, no request was sent")
	}

	// Output: invalid event ID, no request was sent
}

func ExampleAsLabelSubmissionRejectedError() {
	client := fingerprint.New(fingerprint.WithAPIKey("SECRET_API_KEY"))

	_, _, err := client.SubmitEventFraudLabels(context.TODO(), fingerprint.LabelSubmissionEventRequest{
		EventID: "1735401600000.AbCdEf",
		Labels:  []fingerprint.LabelSubmissionLabel{{Label: "non_fraud", State: true}},
	})

	if rejection, ok := fingerprint.AsLabelSubmissionRejectedError(err); ok {
		for eventID, reasons := range rejection.LabelSubmissionErrors {
			for _, reason := range reasons {
				fmt.Println("rejected:", eventID, reason.Code, reason.Message)
			}
		}
	}
}

func TestErrorHelpersIgnoreOtherErrors(t *testing.T) {
	for name, err := range map[string]error{
		"nil":                   nil,
		"non-API error":         errors.New("boom"),
		"wrapped non-API error": fmt.Errorf("wrapped: %w", errors.New("boom")),
	} {
		t.Run(name, func(t *testing.T) {
			if v, ok := fingerprint.AsErrorResponse(err); ok || v != nil {
				t.Errorf("AsErrorResponse(%v) = %v, %v; want nil, false", err, v, ok)
			}
			if v, ok := fingerprint.AsLabelSubmissionRejectedError(err); ok || v != nil {
				t.Errorf("AsLabelSubmissionRejectedError(%v) = %v, %v; want nil, false", err, v, ok)
			}
		})
	}
}

// customModelError stands in for any error that carries a decoded body, such as a mock error.
type customModelError struct{ model interface{} }

func (e customModelError) Error() string      { return "custom model error" }
func (e customModelError) Model() interface{} { return e.model }

func TestErrorHelpersReadAnyModelError(t *testing.T) {
	errResp := fingerprint.ErrorResponse{Error: fingerprint.Error{Code: fingerprint.ErrorCodeEventNotFound, Message: "not found"}}
	rejection := fingerprint.LabelSubmissionRejectedError{
		Error:    fingerprint.Error{Code: fingerprint.ErrorCodeLabelSubmissionRejected, Message: "rejected"},
		SourceID: "source",
	}
	other := customModelError{model: "another client's body"}

	cases := map[string]struct {
		err           error
		wantCode      fingerprint.ErrorCode
		wantRejection bool
	}{
		"value ErrorResponse":                     {err: customModelError{model: errResp}, wantCode: fingerprint.ErrorCodeEventNotFound},
		"pointer ErrorResponse":                   {err: customModelError{model: &errResp}, wantCode: fingerprint.ErrorCodeEventNotFound},
		"value rejection":                         {err: customModelError{model: rejection}, wantCode: fingerprint.ErrorCodeLabelSubmissionRejected, wantRejection: true},
		"pointer rejection":                       {err: customModelError{model: &rejection}, wantCode: fingerprint.ErrorCodeLabelSubmissionRejected, wantRejection: true},
		"wrapped rejection":                       {err: fmt.Errorf("submit: %w", customModelError{model: rejection}), wantCode: fingerprint.ErrorCodeLabelSubmissionRejected, wantRejection: true},
		"ErrorResponse after another model error": {err: errors.Join(other, customModelError{model: errResp}), wantCode: fingerprint.ErrorCodeEventNotFound},
		"rejection after another model error":     {err: fmt.Errorf("%w: %w", other, customModelError{model: rejection}), wantCode: fingerprint.ErrorCodeLabelSubmissionRejected, wantRejection: true},
		"rejection joined before ErrorResponse":   {err: errors.Join(customModelError{model: rejection}, customModelError{model: errResp}), wantCode: fingerprint.ErrorCodeLabelSubmissionRejected, wantRejection: true},
		"ErrorResponse joined before rejection":   {err: errors.Join(customModelError{model: errResp}, customModelError{model: rejection}), wantCode: fingerprint.ErrorCodeEventNotFound, wantRejection: true},
		"nil pointer ErrorResponse":               {err: customModelError{model: (*fingerprint.ErrorResponse)(nil)}},
		"nil pointer rejection":                   {err: customModelError{model: (*fingerprint.LabelSubmissionRejectedError)(nil)}},
		"model of another type":                   {err: other},
		"no model":                                {err: customModelError{}},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, ok := fingerprint.AsErrorResponse(tc.err)
			if tc.wantCode == "" {
				if ok || got != nil {
					t.Errorf("AsErrorResponse = %v, %v; want nil, false", got, ok)
				}
			} else if !ok || got.Error.Code != tc.wantCode {
				t.Errorf("AsErrorResponse = %v, %v; want code %s", got, ok, tc.wantCode)
			}

			r, ok := fingerprint.AsLabelSubmissionRejectedError(tc.err)
			if ok != tc.wantRejection || (ok && r.SourceID != "source") {
				t.Errorf("AsLabelSubmissionRejectedError = %v, %v; want ok %v", r, ok, tc.wantRejection)
			}
		})
	}
}
