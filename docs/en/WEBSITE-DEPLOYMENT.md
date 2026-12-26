# MITCRL official website — deployment guide

The official domain selected by the owner is **https://mitcrl.com**. The domain is configured into the static source; DNS control, registration and live availability are not independently verified. MITCRL is not a registered trademark of the project and a clearance claim is not made.

## Package

The universal website ZIP includes a static license reader, one-file text generator, original standalone proposal, 25 standalone informational translations (26 texts including English), original visual identity and SEO metadata. No extra policy documents, executables, account, database or backend are necessary. Extract the archive and open index.html or upload the extracted files to the approved document root.

## Shared hosting
1. Verify the SHA-256 checksum of the website ZIP against the matching release list.
2. Back up the current document root. Extract to a staging directory; never overwrite existing files blindly.
3. Preview `index.html`, language links and downloads. Confirm the single-text multilingual generator works locally and downloaded draft bytes match the source.
4. Configure the provider's domain mapping for mitcrl.com. Verify the DNS records supplied by the actual hosting provider; do not copy guessed IP addresses.
5. Provision and verify HTTPS; configure HTTP and www redirects to https://mitcrl.com after DNS/control verification.
6. Publish only after staging acceptance. Confirm sitemap URLs, HTML content, accessibility, certificate and expected redirects. Configure host-level Content-Security-Policy with frame-ancestors 'none', X-Content-Type-Options: nosniff, Referrer-Policy: no-referrer and appropriate HTTPS/HSTS after confirming domain control. Check actual response headers; HTML meta CSP is not proof of those server headers.
7. Roll back by restoring the backed-up document root if acceptance fails.

## GitHub Pages alternative
The included CNAME declares the selected target, not a DNS change or a Pages activation. If using Pages, first verify the domain in the repository owner's GitHub account, then configure the approved Pages deployment and DNS using the host's current instructions. Do not enable a custom domain without confirming control. The open PR does not automatically merge or change repository settings.

## AI rights and search

The license text expresses the proposed reservations. Sitemap and robots metadata do not authorize AI use or establish legal compliance. The release is not proof of live publication.

## Release acceptance

The browser acceptance test runs the extracted website ZIP in Chromium through the runner's installed ChromeDriver. It checks all 26 downloads offline and via a local HTTP server, right-to-left Arabic display, language switching, input handling, mobile layout and a disabled form if a required script fails. The test uses fictional sample inputs and checks exact bytes. This is not a test of mitcrl.com or of actual license adoption.

Live acceptance requires the approved host and domain control, successful HTTPS and certificate checks, correct canonical redirects, matching release bytes for each text and static file, and verification of actual response headers and browser behavior. A ZIP or DNS record alone does not establish deployment.

Owner decision: prepare and verify the website ZIP only for now. Do not activate hosting, change DNS or claim live deployment.
