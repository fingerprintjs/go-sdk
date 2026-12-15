---
'go-sdk': patch
---

`fingerprint.API` and the `ApiService` field on `APIDeleteVisitorDataRequest`, `APIGetEventRequest`, `APISearchEventsRequest`, and `APIUpdateEventRequest` are now deprecated in favor of `ClientInterface` and will be removed in the next major version.
