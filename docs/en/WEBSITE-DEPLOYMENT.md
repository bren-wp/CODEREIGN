# MITCRL official website — deployment guide

The official domain selected by the owner is **https://mitcrl.com**. The domain is configured into the static source; DNS control, registration and live availability are not independently verified. MITCRL is not a registered trademark of the project and a clearance claim is not made.

## Package
The website ZIP is universal: shared hosting, static hosts, CDN deployments and local browsers use the same files. No OS-specific installer. See [universal use](UNIVERSAL-USE.md).
The cross-platform development release workflow packages the validated static `website/` tree as a ZIP with SHA-256 checksums. Extract its contents to the document root of the owner-approved host, preserving relative paths. No backend, database, external scripts or credentials are required.

Included:
- English/Croatian one-click project review ZIP generator with optional advanced settings and individual text/JSON downloads
- Dedicated full-text reader, version archive, clause guide, comparison, adoption, FAQ, verification, project evidence, contact, privacy and terms pages
- Canonical English license consultation draft
- Exact repository project draft policy (not an operative grant)
- 26 language guides, full informational translations when available, RTL support
- Canonical URL metadata, sitemap, robots metadata, CNAME deployment target

## Shared hosting
1. Verify the SHA-256 checksum of the website ZIP against the matching release list.
2. Back up the current document root. Extract to a staging directory; never overwrite existing files blindly.
3. Preview `index.html`, language links and downloads. Confirm the policy builder works locally and downloaded draft bytes match the source.
4. Configure the provider's domain mapping for mitcrl.com. Verify the DNS records supplied by the actual hosting provider; do not copy guessed IP addresses.
5. Provision and verify HTTPS; configure HTTP and www redirects to https://mitcrl.com after DNS/control verification.
6. Publish only after staging acceptance. Confirm sitemap URLs, HTML content, accessibility, certificate and expected redirects.
7. Roll back by restoring the backed-up document root if acceptance fails.

## GitHub Pages alternative
The included CNAME declares the selected target, not a DNS change or a Pages activation. If using Pages, first verify the domain in the repository owner's GitHub account, then configure the approved Pages deployment and DNS using the host's current instructions. Do not enable a custom domain without confirming control. The open PR does not automatically merge or change repository settings.

## AI policy and search
The website includes the exact draft policy from the repository. It is not a finalized license or recognized universal technical opt-out. The sitemap and robots file do not grant any license or authorize AI use. Existing rights and mandatory exceptions remain unaffected.

The release is a development package, not proof of live publication.
