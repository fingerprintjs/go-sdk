package fingerprint

// AsErrorResponse attempts to convert an error to an [openapi.ErrorResponse] and returns a boolean indicating success.
//
// A 422 from [Client.SubmitEventFraudLabels] or [Client.SubmitBulkFraudLabels] converts with the code
// [ErrorCodeLabelSubmissionRejected]. Use [AsLabelSubmissionRejectedError] to read the reasons for each event.
func AsErrorResponse(err error) (*ErrorResponse, bool) {
	if v, ok := errorModel[ErrorResponse](err); ok {
		return v, true
	}
	if v, ok := errorModel[LabelSubmissionRejectedError](err); ok {
		return &ErrorResponse{Error: v.Error}, true
	}
	return nil, false
}

// AsLabelSubmissionRejectedError returns the rejection carried by an error from
// [Client.SubmitEventFraudLabels] or [Client.SubmitBulkFraudLabels] when the API rejected the
// submission (HTTP 422). It returns false for any other error.
func AsLabelSubmissionRejectedError(err error) (*LabelSubmissionRejectedError, bool) {
	return errorModel[LabelSubmissionRejectedError](err)
}

// modelError is an error that carries a decoded response body. The generated API errors implement it.
type modelError interface {
	error
	Model() interface{}
}

// errorModel returns the response body of type T carried by err or an error it wraps, or false
// when there is none. Unlike errors.As, it skips errors whose body has another type.
func errorModel[T any](err error) (*T, bool) {
	if err == nil {
		return nil, false
	}

	if mErr, ok := err.(modelError); ok {
		switch v := mErr.Model().(type) {
		case T:
			return &v, true
		case *T:
			if v != nil {
				return v, true
			}
		}
	}

	switch u := err.(type) {
	case interface{ Unwrap() error }:
		return errorModel[T](u.Unwrap())
	case interface{ Unwrap() []error }:
		for _, e := range u.Unwrap() {
			if v, ok := errorModel[T](e); ok {
				return v, true
			}
		}
	}

	return nil, false
}
