---
'go-sdk': minor
---

**client-interface**: Add the `LabelsClient` interface for mocking label calls through `WithClientInterface`. Label methods return `ErrNotImplemented`, without sending a request, when a custom implementation doesn't support them.
