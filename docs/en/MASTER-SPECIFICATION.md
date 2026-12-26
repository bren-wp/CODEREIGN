# CODEREIGN master specification

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).
Product status: v0.2.6 development candidate. The objective is measurable usability, transparency, interoperability and operational tooling, not untested legal superiority.

## Product positioning
Independent, vendor-neutral framework to communicate rights and permissions for software, technical documentation and other owned material. Distinguish machine-readable declarations, operative license text, actual authorization and evidence of integrity. Users should be able to work entirely offline and without accounts for core tools. Free basic tooling; optional self-hosted registry and organizational features. No advertising or mandatory AI providers. Target users: independent authors, libraries, maintainers, enterprises, legal reviewers and security teams.

## Product comparison and measurable goals
MITCRL proposes explicit purpose-specific permissions; no named vendor exclusions; explicit approved text/version binding; transparent legal exception handling; offline generator and CLI; evidence-based compatibility findings; signed manifests; optional registry with factual metrics. A capability is superior only where reproducibly demonstrated. 
Acceptance: generate a valid policy without network; detect malformed/unknown inputs; emit deterministic normalized output; show unknown compatibility rather than a false positive; protect existing notices; verify exact byte integrity; demonstrate same fixture results on Windows/Linux/macOS; independent counsel review before license approval.

## License family
Community: unrestricted ordinary use, modification, redistribution and commercial use subject to notice; defined training and dataset activities require separate authorization within copyright scope. Protected: additional redistribution constraints, with precise separate authorization. Commercial: negotiated separate written terms. NoAI adds explicit AI prohibition for all seven purposes; Configurable permits separate choices per purpose. All are draft source-available concepts, not OSI-approved. MIT tooling license is separate from project policy and proposed CRL text. No automatic retroactive terms. Users must have rights to covered materials and preserve external terms. No absolute restrictions against statutory rights or mandatory exceptions.

## Policy lifecycle
1. Author identifies rights holder, project, scope of materials, existing license, jurisdiction and intended version.
2. Generator creates draft JSON. Allowed/restricted/consent-required/unspecified are declarations, not legal verdicts.
3. Validator checks version, exact keys, types, bounds, recognized permissions, and deterministic serialization. Unknown means unknown, not denied or allowed.
4. Future binding: versioned operative license text digest, author-approved scope, provenance, explicit grant identifiers, language, effective date, canonical bytes and signature. Do not auto-convert free-form policy to enforceable license.
5. Partial compatibility engine: rules with evidence, affected components, reasons, uncertainty and manual review path. Do not infer legal status from labels alone.
6. Future permission workflow: identify parties, covered materials, activities, duration, retention/deletion, downstream transfers, law, executed authorization. Revocation only per applicable terms and law; preserve previous valid rights.
7. Registry registration is opt-in. No surveillance, private repository extraction, or accusations based on unverified data.
8. Version upgrades require explicit consent and retain old immutable versions.

## Twelve modules and acceptance
| Module | Deliverable | Gate |
|---|---|---|
| License | Three clearly versioned reviewed texts and notices | independent legal review; examples, exceptions, compatibility |
| Studio | Local policy editor/import/export | consistent validation; undo; recover draft; no silent overwrite |
| Generator | JSON policy builder, validation and export | cross-browser; EN/HR; no external traffic; negative tests |
| CLI | Native Go commands | deterministic results; Windows Linux macOS; bounded input |
| Scanner | Read-only license, SPDX, dependency scanning | real fixture corpus; provenance; unknown detection; no symlink escapes |
| Shield | CI action and config | least privilege; no remote code upload; failure reason |
| Registry | Opt-in public project manifests | no fake records; ownership evidence; deletion/correction process |
| Pulse | Verified adoption stats | deduplicate by repository identity; show coverage and timestamp |
| Verify | Byte digests and signed manifests | tamper rejection; trust anchors; rotation/revocation |
| SDK | Versioned contract integrations | conformance corpus and compatibility tests |
| API | Optional REST service | OpenAPI, authorization, limits, recovery, privacy |
| Docs | EN/HR user, developer, legal guides | proofreading; examples tested; no unsupported claims |

## Platform design
Go core/CLI; static local-first TypeScript/JavaScript website; JSON Schema; optional SQLite registry service; REST/OpenAPI; SPDX and CycloneDX output with provenance; Ed25519 signatures and SHA-256 digests using standard libraries. Store no secret keys in Git. Signed manifest formats require canonicalization, key IDs, algorithm/version and verification rules. Digests alone are not proof of ownership.
Web design: responsive semantic layouts; global restrained Midnight/Mint design system; readable typography; accessible focus, contrast and error states; EN/HR generator and 26 localized explanatory guides; no fake logos, counters, ratings or release badges; no blanket claim of WCAG certification. Use real screenshots once browser acceptance exists. 
Security: threat-model untrusted JSON, duplicate keys, oversized input, path traversal, symlink escape, malformed manifests, dependency compromise, unsafe workflow triggers, fake adoption, data loss. Deny network by default in CLI; no writing to project files without explicit command; use atomic writes, backups, and recovery before supporting mutations. Never collect private code or credentials in the registry. 
Performance: report measured test environment, input sizes and peak CPU/RAM/time; target linear scan, bounded parsing and no unnecessary dependencies. No invented measurements.

## Release management
Initial repository baseline -> one development PR -> verified commits -> review -> release, strictly increasing versions. No automatic merge. The development candidate is not complete. Versioned draft license identifiers must not masquerade as official SPDX list identifiers. Before stable: legal/trademark clearance, all 30 acceptance chapters, verified CI matrix, scanner fixtures, rendering/accessibility, SBOM, security/provenance, signed artifacts, recovery tests, measured resource usage. Do not publish unverified stable release.
