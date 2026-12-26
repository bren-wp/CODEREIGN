# Security

Report suspected vulnerabilities privately to the maintainer. Never post credentials or confidential project files.

## Source and cleanup review

The current license is plain text. The website has no application backend, third-party scripts, accounts, cookies or runtime package dependencies. The release includes the English draft, translations and static website.

| Finding | Remediation |
|---|---|
| Legacy CLI, JSON policies, signatures, schemas and old guides were no longer needed for a standalone license. | Removed from the current tree. Original license versions and historical commits remain available. |
| A form could otherwise submit locally entered names if JavaScript failed to load. | Disabled until the generator is ready; CSP blocks form submission and network connections. |
| Untrusted input could contain control, bidirectional or malformed characters. | Bounded inputs, explicit placeholder substitution, safe text output and negative regression tests. |
| The web archive accepted unexpected files and could accidentally publish source artifacts. | Exact allowlist, size bounds, symlink rejection, deterministic archive and exclusive write. |
| Privileged release job previously executed repository packaging scripts. | Packaging and tests run with read-only permissions; release job consumes only named, hashed artifacts and verifies the current approved PR head. |
| Historical feature claims and obsolete navigation were confusing. | Removed stale public pages and documents; retained a single acceptance matrix. |

Technical source checks cover current files, links, license bytes, browser script input, archive contents, local resource policy and CI constraints. These checks are not a guarantee of zero vulnerabilities. The independent security audit, hosting headers, TLS, browser/device acceptance and supply-chain review remain open; no stable release is authorized.

No license can compel every external AI service to comply. Access controls and lawful enforcement are separate.

Local checks also screen for a limited set of recognizable credential patterns; this is not a full secret-history scan. A browser executable was unavailable in the local environment, so actual browser execution and deployed security headers are not verified.

## Browser acceptance

The release workflow now requires the real Chromium test of the extracted ZIP on a hosted runner with ChromeDriver. It checks local HTTP and file URLs, all 26 exact downloads, text-only rendering of special characters, invalid fields, disabled initialization on missing scripts, mobile layout and network requests. There is no skip or mock-success path when ChromeDriver is unavailable. The local environment does not have a usable browser/driver. Independent penetration testing and deployed response headers are still not verified.
