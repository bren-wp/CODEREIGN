# MITCRL — MIT + Creator Rights License

**Ordinary development freedom. Explicit consent for reserved AI uses.**

MITCRL is an independent, vendor-neutral proposed source-available license, published under the owner-selected designation [Brendigo LTD](https://brendigo.com). CODEREIGN is the project repository and optional tooling. Legal entity designation is pending verification; see [repository licensing](LICENSING.md). No institutional affiliation or certification is implied.

> **Consultation draft — not an operative license.** Independent legal review and formal adoption remain necessary. The tools in this repository retain the standard MIT license in the root LICENSE file.

## Read the license
- [MITCRL 1.0 consultation draft 4](versions/MITCRL-1.0-draft-4/LICENSE) — exact versioned text
- [MITCRL website source](website/index.html) — local license-first website and policy generator
- [Adoption guide](docs/en/MITCRL-GUIDE.md) · [Repository licensing](LICENSING.md) · [Root MITCRL draft](LICENSE-MITCRL)
- [Hrvatski](README.hr.md)

## Why MITCRL?
The proposed license permits ordinary use, commercial development, modification and redistribution while asking for separate consent for defined AI activities. The rules address activities, not named AI companies. Session-directed coding assistance is distinct from training and reusable datasets. Existing third-party licenses and mandatory statutory exceptions remain unaffected.

MITCRL uses its own terms and branding. Proposed permissions are not enforceable merely because they appear in this repository.

## AI policy selection
The repository includes an explicit [all-AI-restricted declaration](MITCRL-POLICY.json) and [rights notice](RIGHTS-NOTICE.md). The NoAI profile prohibits each AI purpose, including local and remote inference, and cannot be downgraded by a consent record. The configurable profile permits independent selection. These are draft declarations pending lawful adoption; earlier valid grants remain unaffected.

## Intended use and limitations
- Review the draft; do not replace an existing LICENSE or make it operative yet.
- Keep original copyright and third-party notices and obtain contributor authorization.
- A custom license is not automatically OSI-approved. A JSON manifest does not prove a grant.
- No company blacklist or mandatory external service.

## Optional CODEREIGN tools
```sh
go test ./...
go run ./cmd/codereign license
go run ./cmd/codereign profiles
go run ./cmd/codereign validate examples/community-0.2.0.json
```
[Rights engine and CLI](docs/en/RIGHTS-ENGINE-0.2.0.md) · [Master specification](docs/en/MASTER-SPECIFICATION.md) · [Roadmap](ROADMAP.md) · [Brand/domain](branding/DOMAIN-STRATEGY.md) · [Legal framework](docs/en/legal.md) · [Verification](VERIFICATION.txt).

All 30 development chapters and 12 modules remain in scope. Development release status depends on latest-head CI and actual release publication.
