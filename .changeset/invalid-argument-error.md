---
'go-sdk': patch
---

Add `ErrInvalidArgument`, returned when an event, visitor, or label submission source ID is rejected before a request is sent. Previously, methods returned a generic error for an invalid ID. Returning `ErrInvalidArgument` allows the caller to identify this error with `errors.Is`.
