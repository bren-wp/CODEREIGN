# Architecture and interfaces

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).

MITCRL is the public license and website identity; CODEREIGN is its optional technical tooling. The canonical English draft and the JSON schema are separate: a policy expresses intended permissions, not an operative grant.

## Current layers

- `website/`: static HTML/CSS/JavaScript, EN/HR policy generator, deny-all AI control, 26 separate offline language guides; no external scripts, fonts, telemetry, account or backend.
- `core/policy/`: 64 KiB bounded UTF-8 JSON, exact fields, duplicate and trailing-data rejection, complete purpose validation.
- `core/framework/`: five draft profiles, including strict NoAI and configurable; central profile validation shared by manifest creation and verification.
- `core/rights/`: exact-byte SHA-256 work and policy binding, scoped consent, detached Ed25519 verification and v0.3.0 license/issuer-bound signed manifests. Restricted purposes stay restricted even with a valid signature. Unknown purposes fail closed.
- `core/compatibility/`: conservative bare identifier, bounded AND/OR expression and operation-specific rules; cannot establish legal compatibility.
- `versions/`: immutable English draft archive; the current bytes are embedded in CLI and mirrored at the root and website.
- `cmd/codereign/`: read-only local CLI; no default network or file mutation.
- `schemas/`, `examples/`, `tests/`: contract schemas, digest-bound fictional fixtures, regression checks.

## Trust boundaries
The caller independently obtains trusted public keys. Hashes establish byte identity, not ownership. Policy/manifest records must not be interpreted as legal authorization. A project may choose to deny all AI, but external systems must cooperate; no technical download block is claimed.

## Future layers
Scanner, dependency analysis, full Shield, SDK/API, Registry, Pulse, complete Studio and commercial agreement lifecycle remain pending or partial. See [acceptance matrix](../ACCEPTANCE.md).

Security risks include malicious JSON, paths, symlink substitution, compromised dependencies, trust-key substitution, fabricated manifests, private-code leakage and false legal adoption. No secret keys in Git. Future mutations require backups and recovery, and new network services require explicit authorization and threat review.
