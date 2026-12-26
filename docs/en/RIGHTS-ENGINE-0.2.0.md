# 0.2.0 development rights engine

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).
The executable framework includes three non-operative draft profiles. A v0.2.0 policy explicitly distinguishes inference, retrieval, evaluation, training, fine-tuning, distillation and dataset creation; the 0.1.0 policy remains supported and omitted new activities evaluate as unspecified. The profile is a maximum declaration, not a license grant: a policy can narrow a template but cannot broadly mark reserved activities allowed. IDs are local LicenseRef placeholders and not SPDX-listed.

```sh
go run ./cmd/codereign profiles
go run ./cmd/codereign validate examples/community-0.2.0.json
go run ./cmd/codereign evaluate examples/manifest-0.2.0.json examples/community-0.2.0.json examples/example-work.txt aiTraining example-developer 2026-12-25T00:00:00Z examples/consent-0.2.0.json
go run ./cmd/codereign compatibility GPL-3.0-only LicenseRef-Codereign-Community-1.0-draft combine-distribute
```

Generate your own manifest after separately reviewing profile and policy:
```sh
go run ./cmd/codereign template LicenseRef-Codereign-Community-1.0-draft MyProject MyName > policy.json
go run ./cmd/codereign manifest LicenseRef-Codereign-Community-1.0-draft policy.json my-work.zip > manifest.json
```
Never redirect onto an existing file without intending to overwrite it. CLI itself never writes input files. Manifest addresses exact bytes of one regular work file and policy; any change invalidates binding. Asserted consent binds exact manifest digest, subject, purpose and half-open RFC3339 interval [start,end); evidence is a local reference only, unverified. Missing/nonmatching consent does not become an affirmative result; matching record is reported as asserted-consent-matches, never verified legal permission. Signatures, authority, legal license text binding and revocation enforcement remain future work.

Compatibility covers bare selected identifiers and three specific operation types. CRL drafts require manual review; combined distribution with covered copyleft identifiers flags potential conflict, not a conclusive prohibition. Unknown SPDX expressions remain unknown. Identical standard identifiers are not proof of compatibility. No automated legal judgment or relicense operation.

JSON Schema checks structure; Go checks strict exact top-level fields, duplicate keys, bounds, date ordering, policy maximum and digest linkage. End-to-end examples deliberately use fictional holders and consent evidence.

## Development artifact gate
The branch push workflow tests all three platform runners before packaging their binaries, SHA-256 checksums and publishing the one authorized v0.2.6-dev prerelease. It checks the current branch head and existing tag and does not overwrite versions. Pull-request runs remain read-only. Publication depends on GitHub Actions permissions and successful runs; neither a configured workflow nor a queued run proves publication.

## MITCRL identity and cryptographic verification
`codereign license` emits the canonical MITCRL 1.0 consultation draft. Legacy technical profile IDs are retained to preserve old manifests and schema versions. `verify-manifest MANIFEST POLICY WORK` verifies exact bytes and profile restrictions without evaluating consent. `verify-consent CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX` checks a detached Ed25519 signature over ASCII MITCRL-CONSENT-0.2.0 followed by a NUL octet and the exact consent JSON bytes. The caller must independently obtain the trusted public key (32 bytes hexadecimal); the detached signature is 64 bytes hexadecimal. Never trust a key simply because the assertion supplies it. No private key is requested, uploaded or stored. `evaluate-signed MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX` combines cryptographic verification with existing scope checks. No signature proves legal identity, capacity, revocation status or enforceability.

## Draft 4: explicit AI prohibition and configurable policy
```sh
go run ./cmd/codereign template LicenseRef-MITCRL-NoAI-1.0-draft-4 MyProject MyName
go run ./cmd/codereign template LicenseRef-MITCRL-Configurable-1.0-draft-4 MyProject MyName
go run ./cmd/codereign verify-manifest examples/noai-manifest-0.2.0.json examples/noai-0.2.0.json examples/example-work.txt
```
NoAI requires the complete 0.2.0 schema and every AI purpose to be
`restricted`. Even correctly signed routine consent cannot override a
restricted purpose; configurable grants are evaluated independently.
All unknown purposes fail closed. Collection, ingestion, retention and
transfer inherit the AI purpose in the proposed legal text. The tool does not
intercept network requests or prevent external access. Adopt only finalized
terms with exact policy digest and owner authorization; EU Directive 2019/790
Articles 3 and 4 distinguish statutory research and text/data mining exceptions
(https://eur-lex.europa.eu/eli/dir/2019/790/oj).
