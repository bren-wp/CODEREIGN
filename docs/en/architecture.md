# Architecture and interfaces

The schema is the canonical contract. CLI reads at most 64 KiB of UTF-8 JSON, rejects invalid input, unknown fields, duplicates and extra documents. Allowed permission statuses are allowed, restricted, consent-required and unspecified. Missing or unspecified data never implies permission. The initial validator checks structure, not enforceability.

The browser generator has no backend, telemetry, account or remote fonts. It produces a JSON draft for user inspection. The CLI inspector renders normalized JSON; digest reports the hash of exact bytes (not a signature).

Future modules: scanner (read-only by default, dependency license provenance, no automatic edits), compatibility (rules with evidence and unknown result), Shield (CI checks), Verify (Ed25519 signatures with trusted key metadata, versioning and rotation), Registry (opt-in manifests), Pulse (deduplicated real data), Studio (local policy editor), SDK/OpenAPI (versioned interface), commercial permissions (separate executed grants). API/registry can use SQLite and optional self-hosted backend; static website can run on shared hosting. No placeholder endpoints or fake counters.

Threat model: malicious JSON, duplicate keys, path traversal, symlinks, oversized files, supply-chain dependencies, falsified signatures, untrusted public manifests and leakage of private code. Never represent a checksum as proof of authorship.
