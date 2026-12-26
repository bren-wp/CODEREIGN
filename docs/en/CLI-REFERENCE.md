# CODEREIGN command reference

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).

Run commands from the repository root with Go 1.22 or a compatible later Go toolchain: `go run ./cmd/codereign COMMAND ...`. Release binaries, when published, use the same commands as `codereign COMMAND ...`. All commands read local files; none overwrites source files or contacts an AI provider.

| Command and arguments | Output |
|---|---|
| `version` | Development version |
| `license` | Exact English consultation draft |
| `profiles` | Known draft profiles |
| `template PROFILE PROJECT HOLDER` | New draft policy JSON |
| `check-policy PROFILE POLICY` | Policy/profile consistency; no legal authority claim |
| `validate POLICY` | Strict structure and supported schema |
| `inspect POLICY` | Normalized JSON view |
| `digest FILE` | SHA-256 of exact file bytes |
| `manifest PROFILE POLICY WORK` | Draft manifest with exact SHA-256 bindings |
| `manifest-v3 PROFILE POLICY WORK TRUSTED_PUBLIC_KEY_HEX` | Current license-bound draft manifest |
| `verify-manifest-signed MANIFEST POLICY WORK TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX` | Verify exact license, work, policy, key and detached signature |
| `evaluate-authenticated MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX [CONSENT CONSENT_SIGNATURE_HEX]` | Verify both signatures and scope with the same pinned key |
| `evaluate-revocations MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME TRUSTED_PUBLIC_KEY_HEX MANIFEST_SIGNATURE_HEX CONSENT CONSENT_SIGNATURE_HEX SNAPSHOT SNAPSHOT_SIGNATURE_HEX` | Require a fresh, signed, exact manifest-bound revocation snapshot; no latest-snapshot or legal authority claim |
| `verify-manifest MANIFEST POLICY WORK` | Verify exact byte binding and profile constraints |
| `verify-consent CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX` | Detached Ed25519 verification |
| `evaluate MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME [CONSENT]` | Declared state, asserted consent scope |
| `evaluate-signed MANIFEST POLICY WORK PURPOSE SUBJECT RFC3339_TIME CONSENT TRUSTED_PUBLIC_KEY_HEX SIGNATURE_HEX` | Signature and scope verification |
| `compatibility LEFT RIGHT OPERATION` | Conservative compatibility finding |

## Examples

```sh
go run ./cmd/codereign template LicenseRef-MITCRL-NoAI-1.0-draft-4 Example Owner
go run ./cmd/codereign check-policy LicenseRef-MITCRL-NoAI-1.0-draft-4 MITCRL-POLICY.json
go run ./cmd/codereign verify-manifest examples/noai-manifest-0.2.0.json examples/noai-0.2.0.json examples/example-work.txt
go run ./cmd/codereign evaluate examples/noai-manifest-0.2.0.json examples/noai-0.2.0.json examples/example-work.txt aiInference developer 2026-12-25T00:00:00Z
go run ./cmd/codereign compatibility MIT LicenseRef-MITCRL-NoAI-1.0-draft-4 combine-distribute
```

The example evaluation should produce `declared-restricted`. An unknown purpose is an error. For a configurable policy choose the configurable draft profile; it may authorize one purpose independently without overriding any other purpose. The NoAI profile rejects legacy incomplete policy schemas and every downgrade of a restricted AI purpose.

## Data handling and errors
Policy/manifest/consent JSON is bounded at 64 KiB, must be UTF-8, and rejects duplicate keys, unknown top-level fields, unsupported versions and trailing documents. Regular work files are streamed for SHA-256; a symlink is rejected at the final path component. Nonzero exit indicates invalid input or command failure, not a finding of legal infringement. Technical results include a false legal-authority flag. Keys are caller-supplied public keys; never share private keys. See [security](../../SECURITY.md).

For protocol details and signed fixtures see [Authenticated manifest 0.3.0](AUTHENTICATED-MANIFEST.md). Compatibility supports selected identifiers, bounded AND/OR expressions and three explicitly supported WITH pairs (GPL-2.0-only / Classpath-exception-2.0, GPL-3.0-only / GCC-exception-3.1, Apache-2.0 / LLVM-exception). Exception branches require manual applicability review; unsupported pairs remain unknown. Reference links are returned alongside findings.
