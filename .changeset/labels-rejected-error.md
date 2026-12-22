---
'go-sdk': minor
---

**labels**: Add `AsLabelSubmissionRejectedError` to read the reasons for each event when `SubmitEventFraudLabels` or `SubmitBulkFraudLabels` returns a `422`. `AsErrorResponse` also reads these errors, with the code `label_submission_rejected`
