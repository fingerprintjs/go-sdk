# Fingerprint Pro Server Go SDK

## 8.11.0

### Minor Changes

- **events**: Add `ruleset_updated_at` to `EventRuleActionAllow` and `EventRuleActionBlock` ([c50c5dd](https://github.com/fingerprintjs/go-sdk/commit/c50c5ddda091c7538adaf2c67133eafae7356a79))
- **labels**: Add `SubmitBulkFraudLabels` (`POST /labels/bulk`), `StartFraudLabelsUpload` (`POST /labels/upload`), `ListLabelSubmissions` (`GET /label-submissions`), and `GetLabelSubmission` (`GET /label-submissions/{source_id}`) for async Fraud Label submissions ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **client-interface**: Add the `LabelsClient` interface for mocking label calls through `WithClientInterface`. Label methods return `ErrNotImplemented`, without sending a request, when a custom implementation doesn't support them. ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **labels**: Add `SubmitEventFraudLabels` (`POST /labels`) for submitting confirmed fraud outcomes on events ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **labels**: Add `AsLabelSubmissionRejectedError` to read the reasons for each event when `SubmitEventFraudLabels` or `SubmitBulkFraudLabels` returns a `422`. `AsErrorResponse` also reads these errors, with the code `label_submission_rejected` ([079ad0b](https://github.com/fingerprintjs/go-sdk/commit/079ad0bd605e100e824e56fc7c95c0de38edaa59))
- **events**: Add `category`, `version`, and `threshold` to `LabelsInner`, the items of the `labels` Smart Signal ([ac6591d](https://github.com/fingerprintjs/go-sdk/commit/ac6591dacd98282b017e5e165f50b5cd90e68f0d))
- **events**: Add `vpn_origin_country_confidence` to `Event` (browser events only) ([c50c5dd](https://github.com/fingerprintjs/go-sdk/commit/c50c5ddda091c7538adaf2c67133eafae7356a79))

### Patch Changes

- `fingerprint.API` and the `ApiService` field on `APIDeleteVisitorDataRequest`, `APIGetEventRequest`, `APISearchEventsRequest`, and `APIUpdateEventRequest` are now deprecated in favor of `ClientInterface` and will be removed in the next major version. ([141fdd3](https://github.com/fingerprintjs/go-sdk/commit/141fdd325d00787e4b8ed5f68e6d41b202b7aef8))

## 8.11.0-test.0

### Minor Changes

- **events**: Add `ruleset_updated_at` to `EventRuleActionAllow` and `EventRuleActionBlock` ([c50c5dd](https://github.com/fingerprintjs/go-sdk/commit/c50c5ddda091c7538adaf2c67133eafae7356a79))
- **labels**: Add `SubmitBulkFraudLabels` (`POST /labels/bulk`), `StartFraudLabelsUpload` (`POST /labels/upload`), `ListLabelSubmissions` (`GET /label-submissions`), and `GetLabelSubmission` (`GET /label-submissions/{source_id}`) for async Fraud Label submissions ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **client-interface**: Add the `LabelsClient` interface for mocking label calls through `WithClientInterface`. Label methods return `ErrNotImplemented`, without sending a request, when a custom implementation doesn't support them. ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **labels**: Add `SubmitEventFraudLabels` (`POST /labels`) for submitting confirmed fraud outcomes on events ([951542c](https://github.com/fingerprintjs/go-sdk/commit/951542c881210b19c07e95f5bda2dd95e5ba8348))
- **labels**: Add `AsLabelSubmissionRejectedError` to read the reasons for each event when `SubmitEventFraudLabels` or `SubmitBulkFraudLabels` returns a `422`. `AsErrorResponse` also reads these errors, with the code `label_submission_rejected` ([079ad0b](https://github.com/fingerprintjs/go-sdk/commit/079ad0bd605e100e824e56fc7c95c0de38edaa59))
- **events**: Add `category`, `version`, and `threshold` to `LabelsInner`, the items of the `labels` Smart Signal ([ac6591d](https://github.com/fingerprintjs/go-sdk/commit/ac6591dacd98282b017e5e165f50b5cd90e68f0d))
- **events**: Add `vpn_origin_country_confidence` to `Event` (browser events only) ([c50c5dd](https://github.com/fingerprintjs/go-sdk/commit/c50c5ddda091c7538adaf2c67133eafae7356a79))

### Patch Changes

- `fingerprint.API` and the `ApiService` field on `APIDeleteVisitorDataRequest`, `APIGetEventRequest`, `APISearchEventsRequest`, and `APIUpdateEventRequest` are now deprecated in favor of `ClientInterface` and will be removed in the next major version. ([141fdd3](https://github.com/fingerprintjs/go-sdk/commit/141fdd325d00787e4b8ed5f68e6d41b202b7aef8))

## 8.10.1

### Patch Changes

- `IsValidWebhookSignature` now compares signatures in constant time. ([47ffce7](https://github.com/fingerprintjs/go-sdk/commit/47ffce77308b31613bcec1bad8d4e89aa5ba56f5))

## 8.10.0

### Minor Changes

- **events-search**: Add `compromised_device_integrity` filter query parameter ([ec3e4cd](https://github.com/fingerprintjs/go-sdk/commit/ec3e4cd597e736c3375c0405d9a5a7db1c3fa639))
- **events**: Add `compromised_device_integrity` to `Event` ([ec3e4cd](https://github.com/fingerprintjs/go-sdk/commit/ec3e4cd597e736c3375c0405d9a5a7db1c3fa639))

## 8.10.0-test.0

### Minor Changes

- **events-search**: Add `compromised_device_integrity` filter query parameter ([ec3e4cd](https://github.com/fingerprintjs/go-sdk/commit/ec3e4cd597e736c3375c0405d9a5a7db1c3fa639))
- **events**: Add `compromised_device_integrity` to `Event` ([ec3e4cd](https://github.com/fingerprintjs/go-sdk/commit/ec3e4cd597e736c3375c0405d9a5a7db1c3fa639))

## 8.9.0

### Minor Changes

- **events-search**: The `504` response for the Events Search endpoint is deprecated and will no longer be generated by the Server API. ([1a5f1c8](https://github.com/fingerprintjs/go-sdk/commit/1a5f1c8e9ce57b265e75f174f62e628733bfca5e))
- **events**: The `504` response for the Get Event endpoint is deprecated and will no longer be generated by the Server API. ([1a5f1c8](https://github.com/fingerprintjs/go-sdk/commit/1a5f1c8e9ce57b265e75f174f62e628733bfca5e))
- **events-search**: Add `503` Service Temporarily Unavailable response to the Events Search endpoint ([b67a69e](https://github.com/fingerprintjs/go-sdk/commit/b67a69ec480968adb58f2460384a7a1ce2a70f35))
- **events**: Add `503` Service Temporarily Unavailable response to the Get Event endpoint ([b67a69e](https://github.com/fingerprintjs/go-sdk/commit/b67a69ec480968adb58f2460384a7a1ce2a70f35))

## 8.9.0-test.0

### Minor Changes

- **events-search**: Add `503` Service Temporarily Unavailable response to the Events Search endpoint ([b67a69e](https://github.com/fingerprintjs/go-sdk/commit/b67a69ec480968adb58f2460384a7a1ce2a70f35))
- **events**: Add `503` Service Temporarily Unavailable response to the Get Event endpoint ([b67a69e](https://github.com/fingerprintjs/go-sdk/commit/b67a69ec480968adb58f2460384a7a1ce2a70f35))

## 8.8.0

### Minor Changes

- **events**: Add `device_details` smart signal to `Event` ([652f673](https://github.com/fingerprintjs/go-sdk/commit/652f673ebcc7155928621fbb57535c19024691ff))

### Patch Changes

- **events**: Fix descriptions to use ID rather than Id. Clarify descriptions for Labels. ([652f673](https://github.com/fingerprintjs/go-sdk/commit/652f673ebcc7155928621fbb57535c19024691ff))

## 8.7.1

### Patch Changes

- `GetEvent`, `UpdateEvent`, and `DeleteVisitorData` now validate their ID path parameter and return an error without sending a request when the value is not a valid identifier. ([6b42b61](https://github.com/fingerprintjs/go-sdk/commit/6b42b61ccc834f79f9b78f4a7b0f6dd3235a8877))

## 8.7.0

### Minor Changes

- **events-search**: Add `active_call` filter parameter ([a227e89](https://github.com/fingerprintjs/go-sdk/commit/a227e890a4e83eeccc8ef69abdc4b4661057df3d))
- Add `keyboard_layout_name` to `RawDeviceAttributes` ([a227e89](https://github.com/fingerprintjs/go-sdk/commit/a227e890a4e83eeccc8ef69abdc4b4661057df3d))

## 8.6.0

### Minor Changes

- Add `source` field to `Event` to identify how the event was generated (`device` or `edge`) ([f206d7a](https://github.com/fingerprintjs/go-sdk/commit/f206d7a91bc6d24aa0bbfdee37e2211aeb7488af))

## 8.5.0

### Minor Changes

- **events**: Add `active_call` smart signal to `Event` ([0294280](https://github.com/fingerprintjs/go-sdk/commit/029428082a662f64bfa5bdc7b3ff6abffe258639))
- **events**: Add `keyboard_layout_hash` to `RawDeviceAttributes` ([0294280](https://github.com/fingerprintjs/go-sdk/commit/029428082a662f64bfa5bdc7b3ff6abffe258639))
- **events**: Add `battery_charging` field to `RawDeviceAttributes` ([0294280](https://github.com/fingerprintjs/go-sdk/commit/029428082a662f64bfa5bdc7b3ff6abffe258639))

## 8.4.0

### Minor Changes

- **client-interface**: Add `ClientInterface` and `WithClientInterface` option, allowing custom implementations of the Fingerprint client without needing to implement the low-level API internals required by `WithFingerprintAPI`. `WithFingerprintAPI` is now deprecated in favor of `WithClientInterface`. ([01753fe](https://github.com/fingerprintjs/go-sdk/commit/01753fe82cb4de179a42e44b791e77f6e7cf79e4))
- **events**: Add `device`, `os`, and `os_version` to `Event` ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))
- **events-search**: Add `source` query parameter to filter events by `edge` (Automation Intelligence) source ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))
- **events**: Add `battery_level` and `battery_low_power_mode` to `RawDeviceAttributes` ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))
- **events**: Add `ml_prediction` to `vpn_methods` ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))
- **events**: Add `vpn_ml_score` to `Event` ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))
- **events-search**: Document 404 response for `searchEvents` operation ([a38443c](https://github.com/fingerprintjs/go-sdk/commit/a38443c2d930692398cccf0281f2abb1b8faf20f))

### Patch Changes

- Accept unknown enum values gracefully instead of throwing errors during deserialization ([01753fe](https://github.com/fingerprintjs/go-sdk/commit/01753fe82cb4de179a42e44b791e77f6e7cf79e4))

## 8.3.0

### Minor Changes

- **events-search**: Add `start_date_time` and `end_date_time` RFC3339 timestamp filters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Add `labels` to `Event` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Add `bot_info` filter parameters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Add `unknown` value to `BotInfoCategory` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))

### Patch Changes

- **events**: Clarify availability of proxy and VM ML score signals ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Clarify semantics of `incremental_identification_status` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **visitors**: Clarify rate limits for `deleteVisitorData` operation ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Clarify availability of `rare_device` and `rare_device_percentile_bucket` query parameters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Fix `pagination_key` example ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))

## 8.3.0-test.0

### Minor Changes

- **events-search**: Add `start_date_time` and `end_date_time` RFC3339 timestamp filters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Add Android platform support to `developer_tools` smart signal ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Add `labels` to `Event` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Add iOS platform support to `developer_tools` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Add `bot_info` filter parameters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Add `unknown` value to `BotInfoCategory` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))

### Patch Changes

- **events**: Clarify availability of proxy and VM ML score signals ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Clarify semantics of `incremental_identification_status` ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **visitors**: Clarify rate limits for `deleteVisitorData` operation ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events**: Require `label` on smart signal `Labels` items ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Clarify availability of `rare_device` and `rare_device_percentile_bucket` query parameters ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))
- **events-search**: Fix `pagination_key` example ([9646233](https://github.com/fingerprintjs/go-sdk/commit/9646233c507bef8fe8c9d80dd1cbc5e378a6497a))

## 8.2.0

### Minor Changes

- **events**: Add Device Rarity Smart Signal ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))
- **events**: Add `proxy_ml_score` to `Event` ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))
- **events**: Add `font_hash` and `timezone_offset` fields for the `RawDeviceAttributes` ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))
- **events**: Enable `raw_device_attributes` for Android devices. Only `device_manufacturer` and `device_model` are currently supported for Android devices. ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))
- **events**: Enable `raw_device_attributes` for iOS devices. Only `device_manufacturer`, `device_model`, `hardware_concurrency`, `languages`, and `screen_resolution` are currently supported for iOS devices. ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))
- **events**: Add `request_read_timeout` error code ([a5fe5cb](https://github.com/fingerprintjs/go-sdk/commit/a5fe5cb45568e266f1ca3c19db4f3144ff5fbf27))

## 8.1.0

### Minor Changes

- Add `Simulator` signal for iOS platform ([f6aa653](https://github.com/fingerprintjs/go-sdk/commit/f6aa6535aa69a7deda1bf5b54fa5c895e126ef1f))
- Add `VirtualMachineMlScore` field for `VirtualMachine` signal ([f6aa653](https://github.com/fingerprintjs/go-sdk/commit/f6aa6535aa69a7deda1bf5b54fa5c895e126ef1f))
- Add `highRecallID` and `simulator` fileters for the `SearchEvents` method ([f6aa653](https://github.com/fingerprintjs/go-sdk/commit/f6aa6535aa69a7deda1bf5b54fa5c895e126ef1f))
- Add `TamperingConfidence` and `TamperingMlScore` fields for `Tampering` smart signal ([f6aa653](https://github.com/fingerprintjs/go-sdk/commit/f6aa6535aa69a7deda1bf5b54fa5c895e126ef1f))

### Patch Changes

- Remove `ErrorCodeRequestNotFound` value from the `ErrorCode` enum ([f6aa653](https://github.com/fingerprintjs/go-sdk/commit/f6aa6535aa69a7deda1bf5b54fa5c895e126ef1f))

## 8.0.0

### Major Changes

- Added support for Fingerprint API v4 and removed support for v3 (breaking), along with stability and quality-of-life improvements. See the official migration guide for upgrading from v3 to v4.

  Migration guide: https://docs.fingerprint.com/reference/migrating-from-server-api-v3-to-v4 ([6fc6bad](https://github.com/fingerprintjs/go-sdk/commit/6fc6bad6e8ad07b9ccd674b472ac9be3dcc01a76))

## 8.0.0-test.6

### Minor Changes

- Improve project structure, code generation and documentation ([c8c5277](https://github.com/fingerprintjs/go-sdk/commit/c8c52770aeb02b909ccd9841506399fa710c7e59))

## 8.0.0-test.5

### Minor Changes

- Move generated code to `internal` directory ([f29aacc](https://github.com/fingerprintjs/go-sdk/commit/f29aaccb16673ab07968832d3c1fd0db4b69703a))

## 8.0.0-test.4

### Patch Changes

- Add ruleset evaluation capability to GetEvent ([573f54e](https://github.com/fingerprintjs/go-sdk/commit/573f54e0d07837e4163cd9359d8056725704887d))

## 8.0.0-test.3

### Patch Changes

- Updated docs and examples ([24f8b2b](https://github.com/fingerprintjs/go-sdk/commit/24f8b2b57f5190cbdfa0db4f31ae6649d108e143))

## 8.0.0-test.2

### Patch Changes

- Use directory v8 as the module path ([81f829c](https://github.com/fingerprintjs/go-sdk/commit/81f829ced2c57119048db715a8bc4dd4fa2b7506))

## 8.0.0-test.1

### Patch Changes

- Fixes the module path, now it ends with "/v8" ([7350137](https://github.com/fingerprintjs/go-sdk/commit/7350137f01bbdfd87471148ae7727ed0e4f809e8))

## 8.0.0-test.0

### Major Changes

- Added support for Fingerprint API v4 and removed support for v3 (breaking), along with stability and quality-of-life improvements. See the official migration guide for upgrading from v3 to v4.

  Migration guide: https://docs.fingerprint.com/reference/migrating-from-server-api-v3-to-v4 ([6fc6bad](https://github.com/fingerprintjs/go-sdk/commit/6fc6bad6e8ad07b9ccd674b472ac9be3dcc01a76))

## 7.9.0

### Minor Changes

- **events-search**: Event search now supports a new set of filter parameters: `developer_tools`, `location_spoofing`, `mitm_attack`, `proxy`, `sdk_version`, `sdk_platform`, `environment` ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))
- **webhook**: Add `supplementaryIds` property to the Webhooks schema. ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))
- Add `proximity` signal that represents a fixed geographical zone in a discrete global grid within which the device is observed. ([97c2b14](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/97c2b14e3ee2817ec95b3c8089bcaa9332972352))
- Add `environmentId` property to `identification` ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))

## 7.9.0-test.1

### Minor Changes

- Add `proximity` signal that represents a fixed geographical zone in a discrete global grid within which the device is observed. ([97c2b14](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/97c2b14e3ee2817ec95b3c8089bcaa9332972352))

## 7.9.0-test.0

### Minor Changes

- **events-search**: Event search now supports a new set of filter parameters: `developer_tools`, `location_spoofing`, `mitm_attack`, `proxy`, `sdk_version`, `sdk_platform`, `environment` ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))
- **webhook**: Add `supplementaryIds` property to the Webhooks schema. ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))
- Add `environmentId` property to `identification` ([ff17e0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ff17e0f7d12b0729b01afbfe31e89b3b6bda2d9a))

## 7.8.0

### Minor Changes

- Add `details` object to the `proxy` signal. This field includes the `type` of the detected proxy (`residential` or `data_center`) and the `lastSeenAt` timestamp of when an IP was last observed to show proxy-like behavior. ([b4175d0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b4175d0bd3b47254742c52a8642d8f6d516e6b0c))

## 7.7.0

### Minor Changes

- Mark `replayed` field required in the `identification` product schema. This field will always be present. ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))
- Add `sdk` field with platform metadata to `identification` ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))

### Patch Changes

- Deprecate the Remote Control Detection Smart Signal. This signal is no longer available. ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))

## 7.7.0-test.0

### Minor Changes

- Mark `replayed` field required in the `identification` product schema. This field will always be present. ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))
- Add `sdk` field with platform metadata to `identification` ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))

### Patch Changes

- Deprecate the Remote Control Detection Smart Signal. This signal is no longer available. ([e1387da](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e1387da86f10cecbcaf4fdc57a9cd08fca6dfe62))

## 7.6.0

### Minor Changes

- add `replayed` field to `identification` in Events and Webhooks ([fb28ecb](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/fb28ecb18f86987dfb67616e258c956acf802104))

## 7.5.0

### Minor Changes

- Added explicit enum constant prefixes for better clarity and to avoid name collisions.
  The following existing enums now use prefixed constant names (all new enums will follow this convention):
  - `VpnConfidence`
  - `ErrorCode`
  - `BotdBotResult`
    Deprecated the old unprefixed constant aliases; they will be removed in the next major release. ([ee87334](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ee873348f97f1901afbdddf557ac68aa52e4a8d0))
- Add `confidence` property to the Proxy detection Smart Signal, which now supports both residential and public web proxies. ([a50ee45](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a50ee452d6453185e20d1a42be1d2c8cb14cf90f))

## 7.4.0

### Minor Changes

- **events-search**: Event search now supports a new set of filter parameters: `vpn`, `virtual_machine`, `tampering`, `anti_detect_browser`, `incognito`, `privacy_settings`, `jailbroken`, `frida`, `factory_reset`, `cloned_app`, `emulator`, `root_apps`, `vpn_confidence`, `min_suspect_score`. ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))
- **events-search**: Event search now supports two new filter parameters: `ip_blocklist`, `datacenter` ([d045db5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d045db53dabcc0a6adcbfae35c6d7571095d4eed))

### Patch Changes

- **events**: Update Tampering descriptions to reflect Android support. ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))
- **webhook**: Add `environmentId` property ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))

## 7.4.0-test.1

### Minor Changes

- **events-search**: Event search now supports two new filter parameters: `ip_blocklist`, `datacenter` ([d045db5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d045db53dabcc0a6adcbfae35c6d7571095d4eed))

## 7.4.0-test.0

### Minor Changes

- **events-search**: Event search now supports a new set of filter parameters: `vpn`, `virtual_machine`, `tampering`, `anti_detect_browser`, `incognito`, `privacy_settings`, `jailbroken`, `frida`, `factory_reset`, `cloned_app`, `emulator`, `root_apps`, `vpn_confidence`, `min_suspect_score`. ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))

### Patch Changes

- **events**: Update Tampering descriptions to reflect Android support. ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))
- **webhook**: Add `environmentId` property ([d2d6a3a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d2d6a3a7162e74ffcecebaa06c62f0d93529e9c3))

## 7.3.1

### Patch Changes

- Don't send `null` Tag in `UpdateEvent` operation ([5556ddb](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/5556ddb3c44fca724289cf979da5da063a4ad083))

## 7.3.0

### Minor Changes

- Add `mitmAttack` (man-in-the-middle attack) Smart Signal. ([6472400](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/6472400979adcb805047c04ec4f0466ea832a691))

## 7.2.0

### Minor Changes

- **events-search**: Add a new `events/search` API endpoint. Allow users to search for identification events matching one or more search criteria, for example, visitor ID, IP address, bot detection result, etc. ([a68e3d6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a68e3d68100e1fb4cf94cccced30cbe9ec9bf75d))

## 7.2.0-test.2

### Minor Changes

- **events-search**: Add 'pagination_key' parameter ([7815d8c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/7815d8c51dde845bbceba2d1530503b59177b1b3))

### Patch Changes

- **events-search**: Improve parameter descriptions for `bot`, `suspect` ([8554da9](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8554da95d90a227adedebe73226812faea6395aa))

## 7.2.0-test.1

### Patch Changes

- Allow nullable values in `FingerprintApiSearchEventsOpts` ([8421968](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8421968922e5206b57df315e101a741141a4ea96))

## 7.2.0-test.0

### Minor Changes

- **events-search**: Add a new `events/search` API endpoint. Allow users to search for identification events matching one or more search criteria, for example, visitor ID, IP address, bot detection result, etc. ([a68e3d6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a68e3d68100e1fb4cf94cccced30cbe9ec9bf75d))

## 7.1.2

### Patch Changes

- Make `suspect` in `EventsUpdateRequest` nullable by changing its type to `*bool` ([c00647b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c00647b0127316a294410d6ee248c2aaeeeff220))

## 7.1.2-test.0

### Patch Changes

- Make `suspect` in `EventsUpdateRequest` nullable by changing it's type to `*bool` ([c00647b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c00647b0127316a294410d6ee248c2aaeeeff220))

## 7.1.1

### Patch Changes

- Correctly send `suspect` in `EventsUpdateRequest` when set to `false` ([b114460](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b11446075cef727ed9efc63979e74a753cd4d913))

## 7.1.0

### Minor Changes

- Add `relay` detection method to the VPN Detection Smart Signal ([677a809](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/677a80939eaf827d878971f1767b0517773c3e91))
- **events**: Add a `suspect` field to the `identification` product schema ([677a809](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/677a80939eaf827d878971f1767b0517773c3e91))

## 7.0.0

### Major Changes

The underlying Server API hasn’t changed, but we made SDK type and class generation more precise, resulting in small breaking changes for the SDK itself. This change should make the SDK API a lot more stable going forward

- make `tag` field optional for Webhook ([406a373](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/406a3738e7f280a29bb691257c5b76ef936b387a))
- Provide error message from received response rather than status code text in `ApiError.Error()` ([76a47e1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/76a47e132a9fb85d271ae541c68a6727e8a20914))
- Change `ModelMap` to contain any possible property, not just strings ([f4a0749](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/f4a07499a69e758690313380a0138052ead5f327))
- Always throw `sdk.Error` from all Fingerprint API methods ([c02c7d9](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c02c7d9420f494cc080ada5c10b193c5bfc9ee1c))
- - Remove the `BrowserDetails` field `botProbability`.
  - Update the `IdentificationConfidence` field `score` type format: `float` -> `double`.
  - Make the `RawDeviceAttributeError` field `name` **optional** .
  - Make the `RawDeviceAttributeError` field `message` **optional** .
  - **events**: Remove the `EventsResponse` field `error`.
    - [note]: The errors are represented by `ErrorResponse` model.
  - **events**: Update the `HighActivity` field `dailyRequests` type format: `number` -> `int64`.
  - **events**: Specify the `Tampering` field `anomalyScore` type format: `double`.
  - **webhook**: Make the `Webhook` fields **optional**: `visitorId`, `visitorFound`, `firstSeenAt`, `lastSeenAt`, `browserDetails`, `incognito`.
  - **webhook**: Make the `WebhookClonedApp` field `result` **optional**.
  - **webhook**: Make the `WebhookDeveloperTools` field `result` **optional**.
  - **webhook**: Make the `WebhookEmulator` field `result` **optional**.
  - **webhook**: Make the `WebhookFactoryReset` fields `time` and `timestamp` **optional**.
  - **webhook**: Make the `WebhookFrida` field `result` **optional**.
  - **webhook**: Update the `WebhookHighActivity` field `dailyRequests` type format: `number` -> `int64`.
  - **webhook**: Make the `WebhookIPBlocklist` fields `result` and `details` **optional**.
  - **webhook**: Make the `WebhookJailbroken` field `result` **optional**.
  - **webhook**: Make the `WebhookLocationSpoofing` field `result` **optional**.
  - **webhook**: Make the `WebhookPrivacySettings` field `result` **optional**.
  - **webhook**: Make the `WebhookProxy` field `result` **optional**.
  - **webhook**: Make the `WebhookRemoteControl` field `result` **optional**.
  - **webhook**: Make the `WebhookRootApps` field `result` **optional**.
  - **webhook**: Make the `WebhookSuspectScore` field `result` **optional**.
  - **webhook**: Make the `WebhookTampering` fields `result`, `anomalyScore` and `antiDetectBrowser` **optional**.
  - **webhook**: Specify the `WebhookTampering` field `anomalyScore` type format: `double`.
  - **webhook**: Make the `WebhookTor` field `result` **optional**.
  - **webhook**: Make the `WebhookVelocity` fields **optional**: `distinctIp`, `distinctLinkedId`, `distinctCountry`, `events`, `ipEvents`, `distinctIpByLinkedId`, `distinctVisitorIdByLinkedId`.
  - **webhook**: Make the `WebhookVirtualMachine` field `result` **optional**.
  - **webhook**: Make the `WebhookVPN` fields **optional**: `result`, `confidence`, `originTimezone`, `methods`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- - Rename `BotdResult` -> `Botd`.
  - Rename `BotdDetectionResult` -> `BotdBot`:
    - Extract `result` type as `BotdBotResult`.
  - Rename `ClonedAppResult` -> `ClonedApp`.
  - Rename `DeveloperToolsResult` -> `DeveloperTools`.
  - Rename `EmulatorResult` -> `Emulator`.
  - Refactor error models:
    - Remove `ErrorCommon403Response`, `ErrorCommon429Response`, `ErrorEvent404Response`, `TooManyRequestsResponse`, `ErrorVisits403`, `ErrorUpdateEvent400Response`, `ErrorUpdateEvent409Response`, `ErrorVisitor400Response`, `ErrorVisitor404Response`, `IdentificationError`, `ProductError`.
    - Introduce `ErrorResponse` and `ErrorPlainResponse`.
      - [note]: `ErrorPlainResponse` has a different format `{ "error": string }` and it is used only in `GET /visitors`.
    - Extract `error` type as `Error`.
    - Extract `error.code` type as `ErrorCode`.
  - Rename `EventResponse` -> `EventsGetResponse`.
  - Rename `EventUpdateRequest` -> `EventsUpdateRequest`.
  - Rename `FactoryResetResult` -> `FactoryReset`.
  - Rename `FridaResult` -> `Frida`.
  - Rename `IPLocation` -> `Geolocation`:
    - Rename `IPLocationCity` -> `GeolocationCity`.
    - Extract `subdivisions` type as `GeolocationSubdivisions`.
    - Rename `Location` -> `GeolocationContinent`:
    - Introduce a dedicated type `GeolocationCountry`.
    - Rename `Subdivision` -> `GeolocationSubdivision`.
  - Rename `HighActivityResult` -> `HighActivity`.
  - Rename `Confidence` -> `IdentificationConfidence`.
  - Rename `SeenAt` -> `IdentificationSeenAt`.
  - Rename `IncognitoResult` -> `Incognito`.
  - Rename `IpBlockListResult` -> `IPBlocklist`:
    - Extract `details` type as `IPBlocklistDetails`.
  - Rename `IpInfoResult` -> `IPInfo`:
    - Rename `IpInfoResultV4` -> `IPInfoV4`.
    - Rename `IpInfoResultV6` -> `IPInfoV6`.
    - Rename `ASN` -> `IPInfoASN`.
    - Rename `DataCenter` -> `IPInfoDataCenter`.
  - Rename `JailbrokenResult` -> `Jailbroken`.
  - Rename `LocationSpoofingResult` -> `LocationSpoofing`.
  - Rename `PrivacySettingsResult` -> `PrivacySettings`.
  - Rename `ProductsResponse` -> `Products`:
    - Rename inner types: `ProductsResponseIdentification` -> `ProductIdentification`, `ProductsResponseIdentificationData` -> `Identification`, `ProductsResponseBotd` -> `ProductBotd`, `SignalResponseRootApps` -> `ProductRootApps`, `SignalResponseEmulator` -> `ProductEmulator`, `SignalResponseIpInfo` -> `ProductIPInfo`, `SignalResponseIpBlocklist` -> `ProductIPBlocklist`, `SignalResponseTor` -> `ProductTor`, `SignalResponseVpn` -> `ProductVPN`, `SignalResponseProxy` -> `ProductProxy`, `ProxyResult` -> `Proxy`, `SignalResponseIncognito` -> `ProductIncognito`, `SignalResponseTampering` -> `ProductTampering`, `SignalResponseClonedApp` -> `ProductClonedApp`, `SignalResponseFactoryReset` -> `ProductFactoryReset`, `SignalResponseJailbroken` -> `ProductJailbroken`, `SignalResponseFrida` -> `ProductFrida`, `SignalResponsePrivacySettings` -> `ProductPrivacySettings`, `SignalResponseVirtualMachine` -> `ProductVirtualMachine`, `SignalResponseRawDeviceAttributes` -> `ProductRawDeviceAttributes`, `RawDeviceAttributesResultValue` -> `RawDeviceAttributes`, `SignalResponseHighActivity` -> `ProductHighActivity`, `SignalResponseLocationSpoofing` -> `ProductLocationSpoofing`, `SignalResponseSuspectScore` -> `ProductSuspectScore`, `SignalResponseRemoteControl` -> `ProductRemoteControl`, `SignalResponseVelocity` -> `ProductVelocity`, `SignalResponseDeveloperTools` -> `ProductDeveloperTools`.
    - Extract `identification.data` type as `Identification`.
  - Rename `RawDeviceAttributesResult` -> `RawDeviceAttributes`:
    - Extract item type as `RawDeviceAttribute`.
    - Extract `error` type as `RawDeviceAttributeError`.
  - Rename `RemoteControlResult` -> `RemoteControl`.
  - Rename `RootAppsResult` -> `RootApps`.
  - Rename `SuspectScoreResult` -> `SuspectScore`.
  - Extract new model `Tag`.
  - Rename `TamperingResult` -> `Tampering`.
  - Rename `TorResult` -> `Tor`.
  - Rename `VelocityResult` -> `Velocity`:
    - Rename `VelocityIntervals` -> `VelocityData`.
    - Rename `VelocityIntervalResult` -> `VelocityIntervals`.
  - Rename `VirtualMachineResult` -> `VirtualMachine`.
  - Rename the `Visit` field `ipLocation` type `DeprecatedIPLocation` -> `DeprecatedGeolocation`.
    - Instead of `DeprecatedIPLocationCity` use common `GeolocationCity`
  - Rename `Response` -> `VisitorsGetResponse`.
    - Omit extra inner type `ResponseVisits`
  - Rename `VpnResult` -> `VPN`.
    - Extract `confidence` type as `VPNConfidence`.
    - Extract `methods` type as `VPNMethods`.
  - Rename `WebhookVisit` -> `Webhook`.
    - Introduce new inner types: `WebhookRootApps`, `WebhookEmulator`, `WebhookIPInfo`, `WebhookIPBlocklist`, `WebhookTor`, `WebhookVPN`, `WebhookProxy`, `WebhookTampering`, `WebhookClonedApp`, `WebhookFactoryReset`, `WebhookJailbroken`, `WebhookFrida`, `WebhookPrivacySettings`, `WebhookVirtualMachine`, `WebhookRawDeviceAttributes`, `WebhookHighActivity`, `WebhookLocationSpoofing`, `WebhookSuspectScore`, `WebhookRemoteControl`, `WebhookVelocity`, `WebhookDeveloperTools`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- Rename errors models related to visits:
  - rename `ErrorVisitsDelete400Response` to `ErrorVisitor400Response`
  - rename `ErrorVisitsDelete404ResponseError` to `ErrorVisitor404ResponseError`
  - rename `ErrorVisitsDelete404Response` to `ErrorVisitor404Response` ([fe7e9f7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/fe7e9f74c82347043e41e7755a97790e77ed35e2))

### Minor Changes

- **related-visitors**: Add GET `/related-visitors` endpoint ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))
- Added new `ipEvents`, `distinctIpByLinkedId`, and `distinctVisitorIdByLinkedId` fields to the `velocity` Smart Signal. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- - Make the `GeolocationCity` field `name` **required**.
  - Make the `GeolocationSubdivision` field `isoCode` **required**.
  - Make the `GeolocationSubdivision` field `name` **required**.
  - Make the `IPInfoASN` field `name` **required** .
  - Make the `IPInfoDataCenter` field `name` **required**.
  - Add **optional** `IdentificationConfidence` field `comment`.
  - **events**: Add **optional** `Botd` field `meta`.
  - **events**: Add **optional** `Identification` field `components`.
  - **events**: Make the `VPN` field `originCountry` **required**.
  - **visitors**: Add **optional** `Visit` field `components`.
  - **webhook**: Add **optional** `Webhook` field `components`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- **visitors**: Add the confidence field to the VPN Detection Smart Signal ([782dc59](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/782dc59fa7c87835071c5b37e3d120e06a1591ef))
- Remove `ipv4` format from `ip` field in `Botd`, `Identification`, `Visit` and `Webhook` models. ([1bda1e3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1bda1e3027c51a8b27ecc9f87bccb0c5e09bcc39))
- **events**: Add `antiDetectBrowser` detection method to the `tampering` Smart Signal. ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))
- Provide ErrorCode in `Code()` method in `ApiError` ([76a47e1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/76a47e132a9fb85d271ae541c68a6727e8a20914))
- **events**: Introduce `PUT` endpoint for `/events` API ([e9df386](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e9df386d101da407e6bf16b59bca4f47d5690246))

### Patch Changes

- **related-visitors**: Add mention that the API is billable ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))
- Remove unused `Model` struct ([d398848](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d39884830b68ebe5eb8a600b14bb862ac36a949d))

## 7.0.0-test.2

### Major Changes

- Provide error message from received response rather than status code text in `ApiError.Error()` ([76a47e1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/76a47e132a9fb85d271ae541c68a6727e8a20914))
- Always throw `sdk.Error` from all Fingerprint API methods ([c02c7d9](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c02c7d9420f494cc080ada5c10b193c5bfc9ee1c))

### Minor Changes

- Provide ErrorCode in `Code()` method in `ApiError` ([76a47e1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/76a47e132a9fb85d271ae541c68a6727e8a20914))

## 7.0.0-test.1

### Major Changes

- - Remove the `BrowserDetails` field `botProbability`.
  - Update the `IdentificationConfidence` field `score` type format: `float` -> `double`.
  - Make the `RawDeviceAttributeError` field `name` **optional** .
  - Make the `RawDeviceAttributeError` field `message` **optional** .
  - **events**: Remove the `EventsResponse` field `error`.
    - [note]: The errors are represented by `ErrorResponse` model.
  - **events**: Update the `HighActivity` field `dailyRequests` type format: `number` -> `int64`.
  - **events**: Specify the `Tampering` field `anomalyScore` type format: `double`.
  - **webhook**: Make the `Webhook` fields **optional**: `visitorId`, `visitorFound`, `firstSeenAt`, `lastSeenAt`, `browserDetails`, `incognito`.
  - **webhook**: Make the `WebhookClonedApp` field `result` **optional**.
  - **webhook**: Make the `WebhookDeveloperTools` field `result` **optional**.
  - **webhook**: Make the `WebhookEmulator` field `result` **optional**.
  - **webhook**: Make the `WebhookFactoryReset` fields `time` and `timestamp` **optional**.
  - **webhook**: Make the `WebhookFrida` field `result` **optional**.
  - **webhook**: Update the `WebhookHighActivity` field `dailyRequests` type format: `number` -> `int64`.
  - **webhook**: Make the `WebhookIPBlocklist` fields `result` and `details` **optional**.
  - **webhook**: Make the `WebhookJailbroken` field `result` **optional**.
  - **webhook**: Make the `WebhookLocationSpoofing` field `result` **optional**.
  - **webhook**: Make the `WebhookPrivacySettings` field `result` **optional**.
  - **webhook**: Make the `WebhookProxy` field `result` **optional**.
  - **webhook**: Make the `WebhookRemoteControl` field `result` **optional**.
  - **webhook**: Make the `WebhookRootApps` field `result` **optional**.
  - **webhook**: Make the `WebhookSuspectScore` field `result` **optional**.
  - **webhook**: Make the `WebhookTampering` fields `result`, `anomalyScore` and `antiDetectBrowser` **optional**.
  - **webhook**: Specify the `WebhookTampering` field `anomalyScore` type format: `double`.
  - **webhook**: Make the `WebhookTor` field `result` **optional**.
  - **webhook**: Make the `WebhookVelocity` fields **optional**: `distinctIp`, `distinctLinkedId`, `distinctCountry`, `events`, `ipEvents`, `distinctIpByLinkedId`, `distinctVisitorIdByLinkedId`.
  - **webhook**: Make the `WebhookVirtualMachine` field `result` **optional**.
  - **webhook**: Make the `WebhookVPN` fields **optional**: `result`, `confidence`, `originTimezone`, `methods`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- - Rename `BotdResult` -> `Botd`.
  - Rename `BotdDetectionResult` -> `BotdBot`:
    - Extract `result` type as `BotdBotResult`.
  - Rename `ClonedAppResult` -> `ClonedApp`.
  - Rename `DeveloperToolsResult` -> `DeveloperTools`.
  - Rename `EmulatorResult` -> `Emulator`.
  - Refactor error models:
    - Remove `ErrorCommon403Response`, `ErrorCommon429Response`, `ErrorEvent404Response`, `TooManyRequestsResponse`, `ErrorVisits403`, `ErrorUpdateEvent400Response`, `ErrorUpdateEvent409Response`, `ErrorVisitor400Response`, `ErrorVisitor404Response`, `IdentificationError`, `ProductError`.
    - Introduce `ErrorResponse` and `ErrorPlainResponse`.
      - [note]: `ErrorPlainResponse` has a different format `{ "error": string }` and it is used only in `GET /visitors`.
    - Extract `error` type as `Error`.
    - Extract `error.code` type as `ErrorCode`.
  - Rename `EventResponse` -> `EventsGetResponse`.
  - Rename `EventUpdateRequest` -> `EventsUpdateRequest`.
  - Rename `FactoryResetResult` -> `FactoryReset`.
  - Rename `FridaResult` -> `Frida`.
  - Rename `IPLocation` -> `Geolocation`:
    - Rename `IPLocationCity` -> `GeolocationCity`.
    - Extract `subdivisions` type as `GeolocationSubdivisions`.
    - Rename `Location` -> `GeolocationContinent`:
    - Introduce a dedicated type `GeolocationCountry`.
    - Rename `Subdivision` -> `GeolocationSubdivision`.
  - Rename `HighActivityResult` -> `HighActivity`.
  - Rename `Confidence` -> `IdentificationConfidence`.
  - Rename `SeenAt` -> `IdentificationSeenAt`.
  - Rename `IncognitoResult` -> `Incognito`.
  - Rename `IpBlockListResult` -> `IPBlocklist`:
    - Extract `details` type as `IPBlocklistDetails`.
  - Rename `IpInfoResult` -> `IPInfo`:
    - Rename `IpInfoResultV4` -> `IPInfoV4`.
    - Rename `IpInfoResultV6` -> `IPInfoV6`.
    - Rename `ASN` -> `IPInfoASN`.
    - Rename `DataCenter` -> `IPInfoDataCenter`.
  - Rename `JailbrokenResult` -> `Jailbroken`.
  - Rename `LocationSpoofingResult` -> `LocationSpoofing`.
  - Rename `PrivacySettingsResult` -> `PrivacySettings`.
  - Rename `ProductsResponse` -> `Products`:
    - Rename inner types: `ProductsResponseIdentification` -> `ProductIdentification`, `ProductsResponseIdentificationData` -> `Identification`, `ProductsResponseBotd` -> `ProductBotd`, `SignalResponseRootApps` -> `ProductRootApps`, `SignalResponseEmulator` -> `ProductEmulator`, `SignalResponseIpInfo` -> `ProductIPInfo`, `SignalResponseIpBlocklist` -> `ProductIPBlocklist`, `SignalResponseTor` -> `ProductTor`, `SignalResponseVpn` -> `ProductVPN`, `SignalResponseProxy` -> `ProductProxy`, `ProxyResult` -> `Proxy`, `SignalResponseIncognito` -> `ProductIncognito`, `SignalResponseTampering` -> `ProductTampering`, `SignalResponseClonedApp` -> `ProductClonedApp`, `SignalResponseFactoryReset` -> `ProductFactoryReset`, `SignalResponseJailbroken` -> `ProductJailbroken`, `SignalResponseFrida` -> `ProductFrida`, `SignalResponsePrivacySettings` -> `ProductPrivacySettings`, `SignalResponseVirtualMachine` -> `ProductVirtualMachine`, `SignalResponseRawDeviceAttributes` -> `ProductRawDeviceAttributes`, `RawDeviceAttributesResultValue` -> `RawDeviceAttributes`, `SignalResponseHighActivity` -> `ProductHighActivity`, `SignalResponseLocationSpoofing` -> `ProductLocationSpoofing`, `SignalResponseSuspectScore` -> `ProductSuspectScore`, `SignalResponseRemoteControl` -> `ProductRemoteControl`, `SignalResponseVelocity` -> `ProductVelocity`, `SignalResponseDeveloperTools` -> `ProductDeveloperTools`.
    - Extract `identification.data` type as `Identification`.
  - Rename `RawDeviceAttributesResult` -> `RawDeviceAttributes`:
    - Extract item type as `RawDeviceAttribute`.
    - Extract `error` type as `RawDeviceAttributeError`.
  - Rename `RemoteControlResult` -> `RemoteControl`.
  - Rename `RootAppsResult` -> `RootApps`.
  - Rename `SuspectScoreResult` -> `SuspectScore`.
  - Extract new model `Tag`.
  - Rename `TamperingResult` -> `Tampering`.
  - Rename `TorResult` -> `Tor`.
  - Rename `VelocityResult` -> `Velocity`:
    - Rename `VelocityIntervals` -> `VelocityData`.
    - Rename `VelocityIntervalResult` -> `VelocityIntervals`.
  - Rename `VirtualMachineResult` -> `VirtualMachine`.
  - Rename the `Visit` field `ipLocation` type `DeprecatedIPLocation` -> `DeprecatedGeolocation`.
    - Instead of `DeprecatedIPLocationCity` use common `GeolocationCity`
  - Rename `Response` -> `VisitorsGetResponse`.
    - Omit extra inner type `ResponseVisits`
  - Rename `VpnResult` -> `VPN`.
    - Extract `confidence` type as `VPNConfidence`.
    - Extract `methods` type as `VPNMethods`.
  - Rename `WebhookVisit` -> `Webhook`.
    - Introduce new inner types: `WebhookRootApps`, `WebhookEmulator`, `WebhookIPInfo`, `WebhookIPBlocklist`, `WebhookTor`, `WebhookVPN`, `WebhookProxy`, `WebhookTampering`, `WebhookClonedApp`, `WebhookFactoryReset`, `WebhookJailbroken`, `WebhookFrida`, `WebhookPrivacySettings`, `WebhookVirtualMachine`, `WebhookRawDeviceAttributes`, `WebhookHighActivity`, `WebhookLocationSpoofing`, `WebhookSuspectScore`, `WebhookRemoteControl`, `WebhookVelocity`, `WebhookDeveloperTools`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))

### Minor Changes

- **related-visitors**: Add GET `/related-visitors` endpoint ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))
- Added new `ipEvents`, `distinctIpByLinkedId`, and `distinctVisitorIdByLinkedId` fields to the `velocity` Smart Signal. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- - Make the `GeolocationCity` field `name` **required**.
  - Make the `GeolocationSubdivision` field `isoCode` **required**.
  - Make the `GeolocationSubdivision` field `name` **required**.
  - Make the `IPInfoASN` field `name` **required** .
  - Make the `IPInfoDataCenter` field `name` **required**.
  - Add **optional** `IdentificationConfidence` field `comment`.
  - **events**: Add **optional** `Botd` field `meta`.
  - **events**: Add **optional** `Identification` field `components`.
  - **events**: Make the `VPN` field `originCountry` **required**.
  - **visitors**: Add **optional** `Visit` field `components`.
  - **webhook**: Add **optional** `Webhook` field `components`. ([c92322a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c92322a7254db73a80e7500bcadd1f66d2ec7b5c))
- **visitors**: Add the confidence field to the VPN Detection Smart Signal ([782dc59](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/782dc59fa7c87835071c5b37e3d120e06a1591ef))
- Remove `ipv4` format from `ip` field in `Botd`, `Identification`, `Visit` and `Webhook` models. ([1bda1e3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1bda1e3027c51a8b27ecc9f87bccb0c5e09bcc39))
- **events**: Add `antiDetectBrowser` detection method to the `tampering` Smart Signal. ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))

### Patch Changes

- **related-visitors**: Add mention that the API is billable ([e069c8f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e069c8fc35f6dcae9be924b69c42c2409f50c7d9))

## 7.0.0-test.0

### Major Changes

- make `tag` field optional for Webhook ([406a373](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/406a3738e7f280a29bb691257c5b76ef936b387a))
- Change `ModelMap` to contain any possible property, not just strings ([f4a0749](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/f4a07499a69e758690313380a0138052ead5f327))
- Rename errors models related to visits:
  - rename `ErrorVisitsDelete400Response` to `ErrorVisitor400Response`
  - rename `ErrorVisitsDelete404ResponseError` to `ErrorVisitor404ResponseError`
  - rename `ErrorVisitsDelete404Response` to `ErrorVisitor404Response` ([fe7e9f7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/fe7e9f74c82347043e41e7755a97790e77ed35e2))

### Minor Changes

- **events**: Introduce `PUT` endpoint for `/events` API ([e9df386](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e9df386d101da407e6bf16b59bca4f47d5690246))

### Patch Changes

- Remove unused `Model` struct ([d398848](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/d39884830b68ebe5eb8a600b14bb862ac36a949d))

## [6.1.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v6.0.0...v6.1.0) (2024-07-30)

### Features

- add velocity, remote control and developer tools smart signals ([a66f05c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a66f05cc3b743f3ddf3467bc79afaa9311cf2073))

## [6.0.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v5.0.2...v6.0.0) (2024-06-27)

### ⚠ BREAKING CHANGES

- it is now easier to check for too many requests error (429):

```go
	response, httpRes, err := client.FingerprintApi.GetVisits(auth, visitorId, &opts)
	fmt.Printf("%+v\n", httpRes)

	if err != nil {
		var tooManyRequestsError *sdk.TooManyRequestsError

		if errors.As(err, &tooManyRequestsError) {
			log.Printf("Too many requests, retry after %d seconds", tooManyRequestsError.RetryAfter())
		} else {
			log.Print(err)
		}
	}
```

- rename `GenericSwaggerError` to `ApiError`
- rename `ManyRequestsResponse` to `TooManyRequestsResponse`
- go 1.20 has reached EOL. Minimal supported version of go is now 1.21
- right now we use native `errors` package for joining errors, meaning that multiple error messages are now joined by new line rather than colon (:)
- optional pkg is no longer used in this SDK. Please pass native GO types instead.

### Features

- add `IsValidWebhookSignature` function for validating webhook signature ([a5bf13d](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a5bf13d62171ce06ec031e26a33d27d3f0b851bb))
- add delete API ([0e077c3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/0e077c3546c4a29d4ca8ae42da2eff6c587fee6f))
- add os Mismatch ([30b0215](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/30b0215128f488db116ce29e8c531cbb8718eafb))
- add revision string field to confidence object ([8a2f270](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8a2f270a3cc057dec78bf7b4aaa36522ca960d9c))
- drop support for go 1.20 ([46953bc](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/46953bc345e5d6c8acdb215c2b665b54c91fe5a8))
- drop usage of `github.com/pkg/errors` ([186d30a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/186d30a6ae0135a02f6abd20e0746ee59bee024a))
- introduce `TooManyRequestsError` ([85f3307](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/85f3307c19991a0cb716a6c8f313ed7fa83bccf9))
- provide `HttpResponse()` in `ApiError` ([acd1274](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/acd1274a1e7b157f0b3dad1ff1d9b53a2730b4e6))
- re-write request handling logic ([14b7e7f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/14b7e7f2f26280e5ffe59269273995b17ab19126))
- remove usage of github.com/antihax/optional package ([62db97f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/62db97f9373b7bf929cee3f8b5fccb50d8b82bd8))
- rename `GenericSwaggerError` to `ApiError` ([259b7b4](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/259b7b417c7dcab31021e67aaa34e8daa3e41d82))
- rename `ManyRequestsResponse` to `TooManyRequestsResponse` ([3f66641](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/3f66641c610d34db4cd0657833ff2696948f2f3b))

### Bug Fixes

- allow passing `nil` configuration to `NewAPIClient` ([8234fbe](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8234fbef2bd91cbc4b62ac7061b5c907759e9527))
- move test related dependencies to test module ([298275d](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/298275d75d13298745304916425539f905b0225f))
- use correct error type for `incognito`, `rawDeviceAttributes` and `tampering` in the `GetEvent` method ([c29aea9](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c29aea98fb7f814f19b46225a5656318fc4f81fd))

### Reverts

- Revert "chore(release): 6.0.0-test.1 [skip ci]" ([9916b45](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/9916b459c455951a6247636a9bbccc7cecc3b285))
- "chore(release): 6.0.0-test.1 [skip ci]" ([84ec138](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/84ec138b42fe10a7ffe649c031692da68e2cfaff))

## [5.0.2](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v5.0.1...v5.0.2) (2024-03-28)

### Build System

- **deps:** bump google.golang.org/protobuf from 1.32.0 to 1.33.0 ([b749ff0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b749ff0c678b761c9994290cdf1937033a81cabb))
- **deps:** bump google.golang.org/protobuf in /example ([2fd6964](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/2fd6964c4712d5ade810f96ad91ed0666df784d3))

## [5.0.1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v5.0.0...v5.0.1) (2024-02-27)

### Bug Fixes

- fix version references after a major release ([df759d6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/df759d6f10b10903535dcca4b2ebdf20210d8bf7))

### Documentation

- **README:** update readme requirements section ([4c4776b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/4c4776b0c85bd4cf6392b72058439f47a6925598))

### Build System

- **deps:** bump go version to 1.20 ([469f36a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/469f36a6c25653f6139ca4db06296a1e5dc31980))
- **deps:** dump go to 1.20 in examples ([f88ae65](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/f88ae65521c451d5d76b108a553480e7072bd91b))
- **deps:** update dependencies to latest versions ([ae0189b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ae0189b4b0fa7b9d3a8250b744b5cc55f05fdc7a))
- **deps:** update example project dependencies ([6944d46](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/6944d4662b61a506325c3c5fe1ab7673545d9959))
- **deps:** update project dependencies to latest versions ([b2332a6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b2332a6d92e1e4fdf0192e6b5160c80462dcb27c))

## [5.0.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v4.1.0...v5.0.0) (2024-02-27)

### ⚠ BREAKING CHANGES

- change models for the most smart signals
- make identification field `confidence` optional
- deprecated `ipLocation` field uses `DeprecatedIpLocation` model

### Features

- add `linkedId` field to the `BotdResult` type ([f3dec04](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/f3dec04387eb9f8c1efd889cb2ab28c7822479b2))
- add `SuspectScore` smart signal support ([a6fe1a5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a6fe1a5090109f97514ad2d3db7263080b19ad9b))
- add missed errors structures ([903bf6b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/903bf6b8fd4a931c80ebae1998ad78604343be06))
- fix `ipLocation` deprecation ([ec59bc6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ec59bc6e581f623c6675403d9bf215a811f07a73))
- make identification field `tag` required ([b6e841e](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b6e841e7ef77830f281e2b73e53b36711d86c4d4))
- update `originCountry` field to the`vpn` signal ([6ce55a7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/6ce55a7a6c65c7ec02a7dbb832694393cf7e8b57))
- use shared structures for webhooks and event ([01c1132](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/01c11328af7d5cc10dfa0c01047d6318baf0a24c))

### Bug Fixes

- make fields required according to real API response ([a1c7578](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a1c757859632107bec1e5bd6212185f1d462c417))

## [4.1.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v4.0.0...v4.1.0) (2024-01-31)

### Features

- add method for decoding sealed results ([5ed5c5b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/5ed5c5bb7222727f4816e4e7a4a7cc62b8a055de))

### Bug Fixes

- update module to v4 ([be9c14e](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/be9c14ecfa6ed869f03cac0c4a4de2d641af5217))

## [4.0.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.5.0...v4.0.0) (2024-01-12)

### ⚠ BREAKING CHANGES

- `IpInfo` field `DataCenter` renamed to `Datacenter`

### Features

- deprecate `IPLocation` ([3d142eb](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/3d142eb82f9bbd9267e5b068fbd30f69e8606dd0))
- use `datacenter` instead of the wrong `dataCenter` ([c1d0c01](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/c1d0c0134b984242bb6c026f9c3b10e8582a7a2f))

## [3.5.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.4.2...v3.5.0) (2023-11-27)

### Features

- add `highActivity` and `locationSpoofing` signals, support `originTimezone` for `vpn` signal ([81cc2ab](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/81cc2ab49b7910dc6752b468fa56224f0fd810ab))

### Documentation

- **README:** mention license ([61d5a6a](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/61d5a6a189d20a882acbecbcc8e20b07d39cc464))

## [3.4.2](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.4.1...v3.4.2) (2023-09-20)

### Bug Fixes

- update OpenAPI Schema with `asn` and `dataCenter` signals ([0164fe0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/0164fe009898afb42068fc28f4f7084a72dc27de))
- update OpenAPI Schema with `auxiliaryMobile` method for VPN signal ([193b787](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/193b787ae6378c71bc6da82842afdd53af972894))

## [3.4.1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.4.0...v3.4.1) (2023-08-25)

### Build System

- **deps:** bump golang.org/x/net ([4b21e0b](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/4b21e0bae4ceb181310024f510463d4b4c2c0339))

## [3.4.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.3.0...v3.4.0) (2023-07-31)

### Features

- add raw device attributes ([17cac0f](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/17cac0fd1fa3bd08ebe472bd31a143d814f4e046))

## [3.3.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.2.0...v3.3.0) (2023-07-14)

### Features

- add smart signals support ([17e5854](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/17e5854d90a40641379b0b77839f2d3f47fbc763))

## [3.2.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.1.0...v3.2.0) (2023-06-06)

### Features

- update schema with correct `IpLocation` format and doc updates ([e3b5f78](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e3b5f789b85863bcc81d342878331c870b58f44d))

### Bug Fixes

- fix backtick problem in comments and documentation ([0063c75](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/0063c751b61c8d3990e2e6fbe5c27fd13d3c299f))

## [3.1.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.0.1...v3.1.0) (2023-05-11)

### Features

- update schema and add more signals ([8a7b0c3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8a7b0c3705bd3ae310b2278048868699e3137b99))

### Bug Fixes

- update schema with correct Webhook Signals description ([54f2085](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/54f2085449eb172ca8db511f2ad62051640101fd))
- update schema, add test for undescribed fields case ([2d071a9](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/2d071a9adfc46dd71381368e8f1e554e4f5e9e94))

## [3.0.1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v3.0.0...v3.0.1) (2023-01-30)

### Bug Fixes

- bump version in module name to v3 ([3988bf6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/3988bf62a50aaa48acaa27b58e12997a021a48d0))

## [3.0.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v2.0.0...v3.0.0) (2023-01-30)

### ⚠ BREAKING CHANGES

- changed `before` parameter type from `int32` to `int64`

### Features

- change `before` parameter type in /visits endpoint ([436f3bf](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/436f3bfa14bbd6a4f31eaecc477324b5c0023352))

### Documentation

- **README:** fix invalid install command ([fbb1769](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/fbb1769287dc83b89848455df35943fde8567b70))

## [2.0.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.2.0...v2.0.0) (2023-01-23)

### ⚠ BREAKING CHANGES

- `StSeenAt` type renamed to `SeenAt`

### Features

- generate new source file with updated swagger ([1d94e69](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1d94e698850a2f753b7f1398cdd667a6ae5aea10))
- introduce identification error into EventsResponse ([925334e](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/925334e52b4046b97d6b814f734b81ff2086fee7))
- store RetryAfter in TooManyRequestsResponse ([8239e3c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8239e3cae5e6246440f4ab76fcd605fb78aa50ab))
- Update list of examples in generate.go (new errors) ([a328ad6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a328ad6defbeff6cedc6769b87595fb18f56ba9e))
- update module name to github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/v2 ([aec4af5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/aec4af5bd7ec823dabbbf10ef77203c7881079a0))

### Documentation

- **README:** update referenced module name ([78f5dac](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/78f5dac76507a993ce4f553ece7b4ceb5c39d67f))

## [2.0.0-test.3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v2.0.0-test.2...v2.0.0-test.3) (2023-01-23)

### Features

- update module name to github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/v2 ([aec4af5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/aec4af5bd7ec823dabbbf10ef77203c7881079a0))

## [2.0.0-test.2](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v2.0.0-test.1...v2.0.0-test.2) (2023-01-23)

### Features

- introduce identification error into EventsResponse ([925334e](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/925334e52b4046b97d6b814f734b81ff2086fee7))
- store RetryAfter in TooManyRequestsResponse ([8239e3c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/8239e3cae5e6246440f4ab76fcd605fb78aa50ab))

## [2.0.0-test.1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.2.0...v2.0.0-test.1) (2023-01-18)

### ⚠ BREAKING CHANGES

- `StSeenAt` type renamed to `SeenAt`

### Features

- generate new source file with updated swagger ([1d94e69](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1d94e698850a2f753b7f1398cdd667a6ae5aea10))
- Update list of examples in generate.go (new errors) ([a328ad6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a328ad6defbeff6cedc6769b87595fb18f56ba9e))

## [1.2.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.1.0...v1.2.0) (2022-10-24)

### Features

- update schema to support url field for botd result ([5e0ec6c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/5e0ec6c9c65ec79e20dfbb062c6a7471215852cd))

### Documentation

- **README:** add different region to code example ([3986d6d](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/3986d6df1306666bb03812be05c408ed91ecf0d9))
- **README:** add region section ([a2342cd](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a2342cdc0451982ee5c33bd46704d193a263ddd1))

## [1.1.0](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.2...v1.1.0) (2022-09-19)

### Features

- introduce /event/{request_id} endpoint ([74a39b6](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/74a39b609b64ef2f9b7eae76972d7e4532b1867b))

## [1.0.2](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.1...v1.0.2) (2022-09-01)

### Documentation

- **README:** update template ([0bb3917](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/0bb391711ec3625af7c8ffb2de6bdc525758fbf1))

## [1.0.1](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.0...v1.0.1) (2022-09-01)

### Documentation

- **README:** remove WIP label ([5d910ae](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/5d910ae9a0d43e19647d5982eefec536502f616f))

## 1.0.0 (2022-09-01)

### Features

- add "integrationsInfo" query param ([b326815](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b326815f69b92c3c1d2d691a99c8483753ec6e49))
- create Go SDK ([a5e03b5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a5e03b5b1ad5e58441d88faf992f5f6e08033d55))
- support passing region ([1ba2e94](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1ba2e941ae8fe65abd706f7e5506953b03cde9ab))

### Bug Fixes

- send API key only in headers ([92a4f88](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/92a4f886b6876d878d9c7ca61f6b4e3af34445d6))
- support nil values for time.Time ([459ba4c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/459ba4c8dde6c6e1428fdeb9b0c2975de1a2f1d6))
- use config.json as single source of truth ([519f0d7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/519f0d7b0c7c84fc164c4cf71440a83c87ab6239))

### Documentation

- **README:** fix installation cmd typo ([2017b4c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/2017b4c890cf7d0cb6b9dd1df5a374a8af2e96a4))
- **README:** remove unnecessary import from example ([e6759e7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e6759e71e712cff1508fbfc88a941e68244bbd66))
- **README:** update readme ([ae4e0ea](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ae4e0ea67c95598f3771cd1e7c89189bab17793e))

## [1.0.0-test.5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.0-test.4...v1.0.0-test.5) (2022-08-29)

### Bug Fixes

- send API key only in headers ([92a4f88](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/92a4f886b6876d878d9c7ca61f6b4e3af34445d6))
- support nil values for time.Time ([459ba4c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/459ba4c8dde6c6e1428fdeb9b0c2975de1a2f1d6))

### Documentation

- **README:** fix installation cmd typo ([2017b4c](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/2017b4c890cf7d0cb6b9dd1df5a374a8af2e96a4))
- **README:** remove unnecessary import from example ([e6759e7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/e6759e71e712cff1508fbfc88a941e68244bbd66))

## [1.0.0-test.4](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.0-test.3...v1.0.0-test.4) (2022-08-25)

### Documentation

- **README:** update readme ([ae4e0ea](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/ae4e0ea67c95598f3771cd1e7c89189bab17793e))

## [1.0.0-test.3](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.0-test.2...v1.0.0-test.3) (2022-08-24)

### Bug Fixes

- use config.json as single source of truth ([519f0d7](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/519f0d7b0c7c84fc164c4cf71440a83c87ab6239))

## [1.0.0-test.2](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/compare/v1.0.0-test.1...v1.0.0-test.2) (2022-08-19)

### Features

- add "integrationsInfo" query param ([b326815](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/b326815f69b92c3c1d2d691a99c8483753ec6e49))

## 1.0.0-test.1 (2022-08-19)

### Features

- create Go SDK ([a5e03b5](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/a5e03b5b1ad5e58441d88faf992f5f6e08033d55))
- support passing region ([1ba2e94](https://github.com/fingerprintjs/fingerprint-pro-server-api-go-sdk/commit/1ba2e941ae8fe65abd706f7e5506953b03cde9ab))
