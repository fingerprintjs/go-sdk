package fingerprint

import "github.com/fingerprintjs/go-sdk/v8/internal/argerr"

// ErrInvalidArgument is returned when an argument passed to the SDK is invalid. No request is sent,
// so retrying with the same argument fails again. Check for it with [errors.Is], because the
// returned error has its own message.
var ErrInvalidArgument = argerr.ErrInvalidArgument

// AsErrorResponse attempts to convert an error to an [openapi.ErrorResponse] and returns a boolean indicating success.
func AsErrorResponse(err error) (*ErrorResponse, bool) {
	return firstModel(err, func(m interface{}) (*ErrorResponse, bool) {
		if v, ok := modelAs[ErrorResponse](m); ok {
			return v, true
		}
		if v, ok := modelAs[LabelSubmissionRejectedError](m); ok {
			return &ErrorResponse{Error: v.Error}, true
		}
		return nil, false
	})
}

// AsLabelSubmissionRejectedError returns the rejection carried by an error from
// [Client.SubmitEventFraudLabels] or [Client.SubmitBulkFraudLabels] when the API rejected the
// submission (HTTP 422). It returns false for any other error.
func AsLabelSubmissionRejectedError(err error) (*LabelSubmissionRejectedError, bool) {
	return firstModel(err, modelAs[LabelSubmissionRejectedError])
}

// modelError is an error that carries a decoded response body. The generated API errors implement it.
type modelError interface {
	error
	Model() interface{}
}

// firstModel returns the first response body in err's chain that match accepts, or false when
// there is none. Unlike errors.As, it skips errors whose body match rejects.
func firstModel[T any](err error, match func(interface{}) (*T, bool)) (*T, bool) {
	if err == nil {
		return nil, false
	}

	if mErr, ok := err.(modelError); ok {
		if v, ok := match(mErr.Model()); ok {
			return v, true
		}
	}

	switch u := err.(type) {
	case interface{ Unwrap() error }:
		return firstModel(u.Unwrap(), match)
	case interface{ Unwrap() []error }:
		for _, e := range u.Unwrap() {
			if v, ok := firstModel(e, match); ok {
				return v, true
			}
		}
	}

	return nil, false
}

// modelAs returns m as a *T when it is a T or a non-nil *T.
func modelAs[T any](m interface{}) (*T, bool) {
	switch v := m.(type) {
	case T:
		return &v, true
	case *T:
		return v, v != nil
	}
	return nil, false
}
