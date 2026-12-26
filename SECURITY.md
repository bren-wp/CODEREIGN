# Security

Report suspected security or archive-integrity issues privately to the repository maintainer through GitHub. Do not disclose confidential material or credentials publicly.

The active project contains plain text and a read-only GitHub Actions workflow. No application, executable, runtime library, website or generator is required. CI uses pinned action revisions, disables persisted checkout credentials, checks an exact tracked-file allowlist, tests both license templates, and verifies each archive member against its SHA-256 digest. The archive excludes the workflow and repository history.

Checks detect structural defects and selected credential patterns; they do not prove absence of all vulnerabilities or establish legal effectiveness. Independent legal and security review and actual adoption remain outstanding. Historical commits and releases are preserved, not certified by these checks.

The rights reservation is not a technical access control or an assurance of provider compliance.
