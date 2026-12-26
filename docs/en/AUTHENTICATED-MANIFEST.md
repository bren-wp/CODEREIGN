# Authenticated MITCRL rights manifest — schema 0.3.0

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).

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
A matching key and signature establish only cryptographic evidence. Signer identity, ownership, capacity, delegation, key rotation/revocation, applicable law, finalized license adoption and third-party rights remain independent gates. The same pinned issuer key is required for manifest and consent; delegation and authoritative latest-snapshot discovery remain unsupported. No signature overrides a prohibited purpose.


## Signed revocation snapshots (0.1.0)

The optional native `evaluate-revocations` path requires the manifest, consent and revocation snapshot to be signed against the same independently pinned Ed25519 issuer. The snapshot binds the exact manifest SHA-256, issue/expiry time and up to 256 unique exact consent SHA-256 digests. The detached signature covers ASCII `MITCRL-REVOCATIONS-0.1.0`, one NUL byte, then the exact JSON bytes. [Schema](../../schemas/revocation-0.1.0.schema.json).

The snapshot validity is at most 24 hours; evaluation uses the half-open interval [issuedAt, expiresAt). Missing, stale, future, malformed, wrongly signed or wrongly bound snapshots are rejected. A listed matching consent yields `consent-revoked`. A prohibited purpose remains `declared-restricted` regardless of any consent. A fresh snapshot is not proof that it is the latest: callers must obtain it through a separately trusted channel, and the result always reports `latestSnapshotVerified: false`. There is no global revocation service or legal authority claim. Existing legacy evaluation commands do not check revocation.
