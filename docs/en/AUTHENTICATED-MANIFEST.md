# Authenticated MITCRL rights manifest — schema 0.3.0

This development protocol strengthens evidence, not legal authority. Legacy 0.2.0 manifests remain supported unchanged. Version 0.3.0 supports current NoAI and Configurable draft profiles only.

## Exact bindings

| Field | Meaning |
|---|---|
| schemaVersion | 0.3.0 |
| status | draft |
| profile | Current immutable MITCRL NoAI or Configurable draft profile |
| licenseId | Exact current draft identifier |
| licenseSha256 | SHA-256 of exact embedded canonical English draft |
| workSha256 | SHA-256 of one work file, streamed |
| policySha256 | SHA-256 of exact declaration JSON |
| issuerKeySha256 | SHA-256 of raw 32-byte Ed25519 public key |

The schema is [manifest-0.3.0.schema.json](../../schemas/manifest-0.3.0.schema.json). The verifier requires an independently obtained trusted public key, not a key supplied by the untrusted manifest. Detached signatures use domain separation. Sign exactly the bytes of ASCII `MITCRL-MANIFEST-0.3.0`, one NUL byte, then the original manifest JSON bytes. Consent maintains its separate `MITCRL-CONSENT-0.2.0` domain and must bind the exact signed manifest digest. Do not normalize whitespace, line endings or encoding after signing.

## Local examples

```sh
go run ./cmd/codereign manifest-v3 LicenseRef-MITCRL-NoAI-1.0-draft-4 examples/noai-0.2.0.json examples/example-work.txt examples/fixture-public-key.hex
go run ./cmd/codereign verify-manifest-signed examples/noai-manifest-0.3.0.json examples/noai-0.2.0.json examples/example-work.txt examples/fixture-public-key.hex examples/noai-manifest-0.3.0.sig.hex
go run ./cmd/codereign evaluate-authenticated examples/noai-manifest-0.3.0.json examples/noai-0.2.0.json examples/example-work.txt aiInference example-developer 2026-12-25T00:00:00Z examples/fixture-public-key.hex examples/noai-manifest-0.3.0.sig.hex examples/noai-consent-0.3.0.json examples/noai-consent-0.3.0.sig.hex
```

These fictional fixtures have detached signatures from an ephemeral test key; never trust that key for real projects. No private key is stored or requested. The final example must remain `declared-restricted` despite valid manifest and consent signatures. For consent-required purposes, subject, purpose, validity interval and exact authenticated manifest digest must also match. A partially supplied consent/signature pair is rejected.

## Trust boundaries and remaining work
A matching key and signature establish only cryptographic evidence. Signer identity, ownership, capacity, delegation, key rotation/revocation, applicable law, finalized license adoption and third-party rights remain independent gates. The same pinned issuer key is required for manifest and consent; this protocol does not support delegation or revocation yet. No signature overrides a prohibited purpose.
