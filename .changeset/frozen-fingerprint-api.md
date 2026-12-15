---
'go-sdk': patch
---

`fingerprint.API` no longer grows when endpoints are added, so custom implementations passed to `WithFingerprintAPI` keep compiling
