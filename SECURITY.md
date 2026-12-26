# Security
Report suspected vulnerabilities privately to the repository maintainer; do not publish secrets or exploitable details in public issues. No telemetry or network access in the initial CLI. Treat input as untrusted. Do not claim zero vulnerabilities or stable production readiness without evidence.

Current controls: strict UTF-8 JSON up to 64 KiB, duplicate/unknown fields rejected, exact work/policy digest, strict NoAI profile checks and detached consent signature verification. Trust keys must be independently sourced. NoAI is a declared restriction, not a network firewall. Independent review, verified current dependencies, signed releases and all remaining security gates are pending.

Manifest v0.3.0 now binds the exact embedded draft license, policy, work and independently pinned issuer public key using domain-separated Ed25519 signatures. Consent and manifest must share the same pinned issuer. Signature verification does not establish legal identity or revocation status. Bounded AND/OR/WITH compatibility analysis prevents unbounded alternative expansion.

CI actions are pinned to resolved upstream commit SHAs (checkout v4, setup-go v5, previous release artifact actions); the matrix does not persist checkout credentials. Prerelease retains narrowly scoped contents-write permission only after a successful matrix. Pinning does not replace independent source and vulnerability review.

Static website release packaging rejects source symlinks and hidden paths, uses exclusive archive creation and deterministic metadata, and verifies exact draft and policy mirrors. Do not deploy until the owner confirms the actual mitcrl.com DNS and host control.

Signed issuer revocation snapshots now bind the exact authenticated manifest and consent digests, reject duplicate entries and expired/future/overlong validity intervals, and cannot override a prohibition. The offline verifier cannot establish snapshot latestness, signer authority or global revocation; those remain production gates.

Current standalone website generator operates locally, uses bounded names/year, rejects control and bidirectional override characters, inserts three placeholders only, and never modifies terms. Translated and downloaded bytes are compared with source; legacy duplicate browser generator removed. No JSON or executable files in public packages. Historical source-tool security sections above do not describe requirements for public license adoption. Full independent review remains pending.
