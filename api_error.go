package fingerprint

// AsErrorResponse returns the [ErrorResponse] carried by err, or false when err carries none.
//
// A 422 from [Client.SubmitEventFraudLabels] or [Client.SubmitBulkFraudLabels] also returns
// true, with the code [ErrorCodeLabelSubmissionRejected]. To read the reasons listed for the
// events at fault, use [AsLabelSubmissionRejectedError].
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
// submission with a 422. It returns false for any other error.
//
// Nothing in a rejected submission was stored or queued. LabelSubmissionErrors lists the
// reasons for each event at fault, so they can all be fixed before submitting again.
func AsLabelSubmissionRejectedError(err error) (*LabelSubmissionRejectedError, bool) {
	return errorModel[LabelSubmissionRejectedError](err)
}

// modelError is an error that carries a decoded response body. The generated API errors implement it.
type modelError interface {
	error
	Model() interface{}
}

// errorModel returns the first response body of type T carried by err or by an error it wraps,
// or false when there is none. Unlike errors.As, it keeps looking past errors whose body has
// another type, so an unrelated error earlier in a joined or wrapped chain doesn't hide ours.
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
