# CODEREIGN

**Your code. Your rights. Your rules.**

Independent developer rights and licensing tools. CODEREIGN is vendor-neutral and offline-first. This repository is a **v0.1.0 development foundation**, not a legally approved CRL license or a stable production release.

![CODEREIGN logo](branding/logo.svg)

## Implemented
- Versioned policy specification and JSON Schema
- Go policy validator, inspector and SHA-256 digest tool
- Offline browser policy generator (JSON export)
- Automated Go tests and cross-platform CI definition
- Original visual identity and English/Croatian documentation

## Start
```sh
go test ./...
go run ./cmd/codereign validate examples/community.json
go run ./cmd/codereign inspect examples/community.json
go run ./cmd/codereign digest examples/community.json
```

Open `website/index.html` in a browser to generate a draft policy locally. No registration or transmission required. Check exported policies with the CLI.

## Important
The policy expresses intended permissions; it is not itself a license grant, legal verdict, or technical access control. CRL Community, Protected and Commercial are proposals requiring independent legal review. Existing author rights and license grants are not overridden. The tooling is proposed under MIT; the CRL concepts are not OSI-approved.

[Roadmap](ROADMAP.md) · [Architecture](docs/en/architecture.md) · [Legal framework](docs/en/legal.md) · [Hrvatski](README.hr.md)

## Verification
See [VERIFICATION.txt](VERIFICATION.txt) for actual local checks. Go source and CI are provided but compilation and Go tests remain unverified in the preparation environment.

## Project blueprint and launch
- [Master specification](docs/en/MASTER-SPECIFICATION.md) — module acceptance, roadmap and comparison principles
- [Brand and domain strategy](branding/DOMAIN-STRATEGY.md) — cleared ownership is a launch gate; no domain purchase yet
- [CRL drafting specification](licenses/drafts/CRL-DESIGN-0.1.0.md) — non-operative and pending legal review
- [Launch and adoption](docs/en/ADOPTION-AND-LAUNCH.md)
- [Croatian master specification](docs/hr/GLAVNA-SPECIFIKACIJA.md)

## v0.2.0 development
The [rights engine](docs/en/RIGHTS-ENGINE-0.2.0.md) now defines native draft profiles, 0.2.0 policy schema, hash-bound manifests, asserted consent scope evaluation and conservative compatibility findings. Cross-platform CI is the release acceptance gate. The website generator remains a legacy 0.1.0 draft-policy editor until its upgrade. No approved CRL legal text, trademark clearance or domain acquisition is claimed.
