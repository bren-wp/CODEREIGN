# Security

Report suspected security or archive-integrity issues privately to the repository maintainer through GitHub. Do not disclose confidential material or credentials publicly.

The active project contains plain text and a read-only GitHub Actions workflow. No application, executable, runtime library, website or generator is required. CI uses pinned action revisions, disables persisted checkout credentials, checks an exact tracked-file allowlist and regular-file modes, compares working bytes with the Git index, checks both development license texts, and verifies each archive member against its SHA-256 digest. The archive excludes the workflow and repository history.

CI builds a deterministic stored ZIP twice, compares its bytes, and rejects deliberately malformed archives with missing, unexpected, traversal, changed-content, changed-manifest or duplicate members. CI also checks completed example fields, rejects seven malformed field cases, and parses the documented HTTP, HTML and robots.txt examples without contacting providers. These are targeted technical regression tests, not a penetration test or actual adoption. The output includes an external archive checksum and the internal content manifest.

Checks detect structural defects and selected credential patterns; they do not prove absence of all vulnerabilities or establish legal effectiveness. Independent review must inspect the exact workflow and pinned action revisions, validate release permissions, verify downloaded release bytes, and record any remediation findings. Independent legal and security review and actual adoption remain outstanding. Historical commits and releases are preserved, not certified by these checks.

The rights reservation and crawler preferences are not technical access controls or an assurance of provider compliance. README examples are deployment guidance, not live settings on this repository or proof of external AI behavior.
