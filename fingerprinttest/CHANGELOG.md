# fingerprinttest

## 1.1.0

### Minor Changes

- Add `fingerprint.LabelsClient` support to `MockClient`, with a `Set...Response` helper for each label method: `SubmitEventFraudLabels`, `SubmitBulkFraudLabels`, `StartFraudLabelsUpload`, `ListLabelSubmissions`, and `GetLabelSubmission`. Requires go-sdk `v8.11.0` or later.

### Patch Changes

- Fix a panic in `MockClient` when a mocked method is set up to return untyped `nil` values, such as `.Return(nil, nil, err)`.

## 1.0.1

### Patch Changes

- Fix the `go.mod` module path. The package now installs as `github.com/fingerprintjs/go-sdk/fingerprinttest`. `v1.0.0` was never installable and should not be used.

## 1.0.0

### Major Changes

- Initial release of `fingerprinttest`, a testing package that provides `MockClient`, an implementation of `fingerprint.ClientInterface` for mocking API calls in unit tests
