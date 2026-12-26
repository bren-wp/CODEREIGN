# MIT + Creator Rights License (MITCRL)

Development package **v0.2.19-dev** · English · Source-available development licenses.

Publisher designation: Brendigo LTD (owner-selected; legal entity status and authority are not independently verified). Official business information: https://brendigo.com.

MITCRL is designed for creators who want royalty-free ordinary use, modification, redistribution and commercial sale while reserving AI-related rights. It consists of two independent development license templates with operative grants when expressly adopted by an authorized rights holder. Unfilled templates do not license a work. Independent legal review is outstanding; these are not stable releases or OSI open-source licenses. The repository's existing [MIT grant](LICENSE) is preserved and these terms do not retroactively revoke it.

| Variant | AI activity | Ordinary commercial and noncommercial use |
|---|---|---|
| [MITCRL NoAI](licenses/MITCRL-NoAI/LICENSE) | Excluded for every provider, including local and self-hosted systems | Permitted on stated terms |
| [MITCRL Selective AI](licenses/MITCRL-Selective-AI/LICENSE) | Excluded for identified providers or expressly scoped services/models | Permitted, including for named providers acting outside the restriction |

The granted rights apply to software, websites, themes, plugins, applications, APIs, documentation, research, databases, photographs, graphics and other protected works, subject to existing component licenses and distribution requirements, only to the extent the licensor controls the relevant rights. Independent material and third-party rights are unaffected. No patent or trademark grant is implied. Nonwaivable moral rights and independently applicable privacy and personality rights remain unaffected.

## Adopting a license

1. Confirm ownership and contributor permissions. Choose exactly one variant. This development edition is available for express adoption; review its suitability and enforceability before adoption.
2. Fill in the year, rights holder, precisely covered work and effective date. For Selective AI, specify the exact entity and any service/model limitation inside LICENSE itself.
3. Expressly adopt the complete filled text by publishing or delivering it with the work; use LICENSE at the project root. Preserve notices in distributions. For media without a project root, attach the license to the work and make its scope clear.
4. Where legally required, publish an appropriate machine-readable reservation for online works; this is separate from the single-file license grant.
5. Keep the chosen version and exclusion list immutable for existing grants. Publish any change for future grants explicitly; prior valid rights remain unaffected.

For photographs, graphics, research, databases and other non-code material, the grant expressly includes display, performance, public communication, database extraction and reutilization where the holder controls those rights. Completing the fields without authorization and communication of the terms is not adoption. No account, website, generator or extra policy file is needed for the license grant; applicable online reservation requirements remain separate.

### Selective AI example (fictional entities)

```text
Copyright (c) 2026 Example Author
Covered Work: Example Project, version 1.0
Effective Date: 2026-12-26
Excluded Providers: Example AI Ltd (all AI activities);
    Sample Systems Inc (only its Sample Assistant service)
```

Name exact legal entities, not just brands. An optional service or model limitation narrows the exclusion; expressly state if a named model is excluded irrespective of host. Independent offline tools are allowed unless the defined exclusion applies. Do not leave an empty or ambiguous list.

## Practical scope

Ordinary compilation, non-AI execution, manual editing, distribution and sales are permitted uses under a valid adoption. AI training, fine-tuning, prompt/context ingestion, inference, dataset construction (including protected synthetic examples), scraping for AI, embeddings/RAG, benchmarks and model distillation fall inside the AI activity definition. NoAI excludes all such licensed activities; Selective AI excludes them only within its specified scope. Independent legal permissions and statutory exceptions remain separate. Merely running software that does not exercise a controlled right may not require a copyright license.

## Legal boundaries and compatibility

- [Directive (EU) 2019/790, Articles 3, 4 and 7](https://eur-lex.europa.eu/eli/dir/2019/790/oj): scientific-research mining by qualifying institutions with lawful access has mandatory protection under Article 3; Article 4 permits certain other mining unless rights have been appropriately reserved. Article 7 protects Article 3 against contrary contractual terms. Not every AI act is necessarily text and data mining.
- [Croatian Copyright and Related Rights Act, Articles 187–188](https://narodne-novine.nn.hr/clanci/sluzbeni/2021_10_111_1941.html): qualifying research exceptions cannot be contracted away; Article 188(5) requires machine-readable reservation for protected content publicly accessible online, including metadata and relevant website/service terms. A plain LICENSE alone may be insufficient. For Selective AI, reserve relevant rights appropriately and separately grant the allowed purposes; the effectiveness of scoped reservations requires review.
- [Regulation (EU) 2024/1689, Article 53(1)(c)](https://eur-lex.europa.eu/eli/reg/2024/1689/oj): providers of general-purpose AI models covered by the provision must maintain a Union copyright compliance policy, including identifying and complying with applicable rights reservations under Article 4(3) of Directive 2019/790. This is not a universal obligation on every user or system and does not guarantee respect for all MITCRL conditions. Scope and transitional rules must be assessed separately.
- [WIPO Copyright Treaty, Articles 10–12](https://www.wipo.int/edocs/pubdocs/en/wipo_pub_226.pdf): national exceptions, technology measures and rights-management information are subject to applicable implementing law; no automatic international remedy is asserted.
- MIT and other permissively licensed components retain their notices and grants. MITCRL cannot remove permissions already granted under MIT. GPL-family licenses generally do not permit added downstream restrictions on covered combined works; do not relicense third-party GPL code under MITCRL. Separate components and dual licensing need case-specific review. An unrestricted alternative grant may independently authorize AI use.
- Purpose/provider restrictions are inconsistent with the [Open Source Definition](https://opensource.org/osd); neither variant is presented as OSI open source. Custom LicenseRef identifiers are custom references, not official SPDX list entries. Record the exact adopted text and provider selection in SPDX records using locally unique identifiers ([SPDX specification](https://spdx.github.io/spdx-spec/v2.3.1/other-licensing-information-detected/)).
- License conditions apply to controlled rights, not unprotected facts or ideas; limits, enforceability, competition law, personal-data obligations, remedies and conflicts of law depend on circumstances and jurisdiction. No guaranteed legal or technical prevention is claimed.

## Making AI restrictions discoverable and enforceable in practice

The license is a rights grant with conditions, not a command executable
by an AI model. The responsible actors are people and organizations
exercising controlled rights. A model may disregard text or may not see
it. A provider or recipient using an excluded activity must obtain
separate authorization if required under applicable law. Neither a
prompt nor a crawler preference substitutes for permission.

### 1. Preserve and identify the applicable license

Place the completed LICENSE alongside the specific protected work,
including in downloadable copies. Put a clear notice in the README,
download page and applicable site/service terms. Identify the work,
rights holder, effective date and exact license version; for Selective
AI, identify the entities and limited scope. Keep prior valid grants
and third-party notices clear. A new restrictive license cannot undo
an earlier MIT grant, including the repository's existing MIT grant.

### 2. Publish machine-readable text and data mining reservations

For online works under the holder's control, publish an appropriate
machine-readable reservation and related site/service terms, where
applicable. The [TDM Reservation Protocol (TDMRep), community group
report](https://www.w3.org/community/reports/tdmrep/CG-FINAL-tdmrep-20240202/)
describes an HTTP response header or HTML metadata signal.

Example HTTP response header for a covered resource:

```http
tdm-reservation: 1
```

Alternative HTML metadata inside the head of a covered HTML page:

```html
<meta name="tdm-reservation" content="1">
```

Verify the actual served headers or metadata, including on downloads,
redirect destinations, CDNs and mirrors under your control. Choose
a supported technique; if multiple signals coexist, keep them consistent.
A value of 1 reserves statutory TDM rights; it does not encode the
full license or a per-provider allowlist. Both variants expressly
reserve controlled TDM rights, then grant their respective allowed
activities under section 2. Publish the exact completed LICENSE
and explanatory site terms alongside the reservation, especially for
Selective AI: allowed providers may rely on the applicable express
grant; an unqualified signal declaring no reservation would undermine
the intended opt-out. The signal is not a guarantee of effective
reservation in every jurisdiction or a universally recognized standard.

### 3. Use documented crawler controls as supplementary signals

The [Robots Exclusion Protocol (RFC 9309)](https://www.rfc-editor.org/rfc/rfc9309.html)
sets crawler access preferences, not access authorization or a license.
Where you control the host, use appropriate provider-documented
directives for the intended resource paths. Example for a host where
the relevant OpenAI training/search and Google-Extended uses are
excluded (do not copy unselected providers into a Selective AI policy):

```text
User-agent: GPTBot
Disallow: /protected/

User-agent: OAI-SearchBot
Disallow: /protected/

User-agent: Google-Extended
Disallow: /protected/
```

[OpenAI crawler documentation](https://developers.openai.com/api/docs/bots)
distinguishes training, search and user-triggered requests; its
user-triggered ChatGPT-User requests may not follow robots.txt.
[Google-Extended documentation](https://developers.google.com/crawling/docs/google-extended)
describes the token's specific scope and limitations; it is not a
general block on Google Search or every AI use. Review current
provider documentation and other applicable controls. The example is
not an exhaustive provider list, universal bot block or evidence of
provider compliance. Git hosting and third-party mirrors may not let a
project owner configure origin headers or robots.txt. A file added to
a repository is not automatically served as an origin-level directive.

### 4. Verify deployment and respond to suspected misuse

Record the published license bytes, SHA-256, URL, effective date,
coverage, relevant response headers and crawler configuration.
Test actual public endpoints (for example, inspect HTTP responses
with curl), and periodically review access logs and settings, where
lawful. User-agent names can be spoofed. For material requiring
confidentiality or real access prevention, keep it private or apply
proper authentication and authorization on a host you control; a
public license and robots.txt do not provide that protection.

For a suspected unauthorized use, retain lawful evidence of the work,
rights, adoption, reservation and specific alleged acts. Contact the
responsible operator through its published rights/complaint channels
or pursue remedies available under applicable law. Section 6 provides
cessation and remedy conditions; no automatic deletion of independent
AI model weights, automatic fines, or guaranteed enforcement is claimed.
A copyright claim still requires a valid legal basis and evidence.

## License compatibility and distribution review

This is a preliminary source-based comparison of license terms, not an
independent legal opinion, certification, or approval of any particular
combined work. Both MITCRL variants have additional use restrictions.
The question is whether recipients retain all rights required by the
other license for the material it covers.

| Existing license | Preliminary conclusion for both variants | Primary text |
|---|---|---|
| MIT | Separate terms for original additions may be possible; preserve the MIT notice and existing grant. An existing MIT copy remains available under MIT. | [MIT](https://opensource.org/license/mit) |
| Apache-2.0 | Different terms on modifications may be possible under section 4, while preserving upstream grants, notices, attribution and change notices; do not imply that Apache rights were withdrawn. | [Apache-2.0, sections 2–4](https://apache.org/licenses/LICENSE-2.0.html) |
| GPL-2.0 / GPL-3.0 | Do not impose MITCRL restrictions on GPL-covered combined works. Independent aggregation is a separate question, not blanket permission to relicense. | [GPL-2.0, sections 2 and 6](https://opensource.org/license/gpl-2.0), [GPL-3.0, sections 5, 7 and 10](https://opensource.org/license/gpl-3.0) |
| LGPL-3.0 | Separate application licensing may be possible under section 4; preserve the library's license, source/relinking and modification/debugging rights. A blanket restriction on the library is not permitted. | [LGPL-3.0, section 4](https://opensource.org/license/lgpl-3.0) |
| MPL-2.0 | Separate files in a larger work may have other terms; do not restrict rights in MPL-covered source or its modifications. | [MPL-2.0, sections 3.1–3.3](https://www.mozilla.org/en-US/MPL/2.0/) |
| CC BY 4.0 | No additional terms may restrict recipients' licensed rights in the original material; independently owned additions may be scoped separately without impairing those rights. | [CC BY 4.0, sections 2–3](https://creativecommons.org/licenses/by/4.0/legalcode) |
| CC BY-SA 4.0 | Share-alike conditions and permitted adapter licenses must be respected; do not use MITCRL as a substitute for the required compatible adapter license. | [CC BY-SA 4.0, section 3](https://creativecommons.org/licenses/by-sa/4.0/legalcode), [compatibility list](https://creativecommons.org/compatible-licenses/) |
| CC0 1.0 | The waived rights or fallback grant cannot be recovered by applying MITCRL to the same material; genuinely new protected contributions may be scoped separately. | [CC0 1.0, sections 2–3](https://creativecommons.org/publicdomain/zero/1.0/legalcode) |
| ODbL 1.0 | Publicly used derivative databases must comply with its share-alike requirements; do not assume MITCRL is an approved compatible license. Distinguish database rights from rights in individual contents. | [ODbL 1.0, sections 2.4 and 4.4](https://opendatacommons.org/licenses/odbl/1-0/) |

Other licenses, including additional GPL-family variants, proprietary assets,
platform terms and patent licenses, require their own version-specific review.
For WordPress, [the project's official licensing statement](https://wordpress.org/about/license/)
identifies GPLv2 or later and explains its position on derivative themes and
plugins. Do not apply a blanket MITCRL grant to GPL-covered WordPress code.

Before distribution: inventory components and their exact notices; identify
the rights owned in each contribution; distinguish independent aggregation,
separate files and derivative/combined works; preserve each original grant;
and obtain separate permission if required. If licensing terms conflict,
do not distribute the affected combination until resolved. A dual-license
recipient may still use the independently available unrestricted grant.

## Development and acceptance

Single active pull request, strict feature freeze, monotonic versions,
no automatic merge. Prior published bytes and valid grants remain intact.
Each development package includes both texts, README, repository notices
and a SHA-256 manifest. The license texts remain the byte-identical development edition 0.2.18-dev, intended for express adoption but not independently reviewed. The package version tracks documentation and verification changes independently from the immutable license edition.

### Stable release gates

The following gates require actual evidence, not author declarations or
automated checks alone. Record each review against the precise candidate
commit and SHA-256 digests of both complete license texts. A change to either
text invalidates the corresponding earlier review until reconfirmed.

| Gate | Required evidence | Status |
|---|---|---|
| Independent legal review | Written assessment from qualified independent counsel; jurisdictions, proposed wording, both variants, exceptions, TDM, competition, remedies, enforceability and unresolved issues | OPEN |
| License compatibility | Source-based matrix above plus independent review of its conclusions, component boundaries and real adoption cases | OPEN |
| Rights-holder adoption | Verified authority and contributor rights for a specific original work; final license bytes, completed fields, effective date and earlier-grant record | OPEN |
| English-language review | Independent proofreading of both exact candidate texts and adoption instructions | OPEN |
| Identity and publisher | Evidence of authority to publish, legal entity designation and name clearance; no assumed corporate registration | OPEN |
| Security acceptance | Independent review of the workflow, pinned dependencies, integrity and secret checks, release procedure and remediation findings | OPEN |
| Publication | Before publication: authorized exact candidate, unique increasing tag, approved stable texts and matching archive/checksums. After publication: verify the tag, release page and downloaded bytes before declaring stable acceptance. | OPEN |

A template-completion test is not an actual legal grant; actual adoption requires authorization and communication with the identified work. A declaration by a
repository maintainer alone is not independent review. An approving reviewer
must identify scope, date, exact digest/commit, findings, resolution of blockers
and approval decision. Keep private personal or privileged documents out of
public Git history; retain a verifiable reference and nonconfidential summary.

No stable v1.0.0 publication is allowed until the first six gates and
the pre-publication requirements for the seventh gate are closed with
evidence. The seventh gate is closed only after the actual published
release and downloaded bytes are verified. No stable acceptance may
be claimed before then. CI intentionally produces development artifacts
only; release publication is a separate authorized action, never an
automatic merge.

### Evidence package and reviewer instructions

The development CI artifact contains the universal ZIP, its SHA-256
checksum, a candidate source manifest and a review request form.
The source manifest binds the checked-out Git commit/tree to the
hashes of all eight tracked files, including both exact license texts
and the workflow, and to the packaged ZIP. The form records the same
candidate identifiers. Neither generated item is a signature,
attestation by counsel or independent security approval.

Use the form to record one actual decision and independently verifiable
evidence per gate. Counsel should assess both the complete NoAI and
Selective AI texts, including effective adoption, scope of controlled
rights, non-AI and selective AI permissions, mandatory exceptions,
TDM reservation effectiveness, competition, prior grants, downstream
notices, third-party responsibility, termination, remedies and
cross-border limits. Review the compatibility matrix against specific
licenses and actual component boundaries; document exceptions and
blockers explicitly.

The English reviewer should inspect the exact legal text and instructions.
The identity check must establish publisher authority and name clearance.
The security reviewer should inspect the pinned workflow actions,
trigger permissions, Git checkout provenance, archive allowlist,
negative tests, release permissions and the downloaded release asset.
Preserve confidential evidence privately; a public summary may use a
nonconfidential reference, date, reviewer role, findings and decision.
Do not commit privileged advice, identity documents, keys or secrets.

For genuine adoption, use two original works (or distinctly scoped
original works under common ownership), one for each variant. Record
rights-holder authority, contributor grants, earlier license history,
the exact completed LICENSE including effective date, and where and
when the complete terms were actually communicated. For publicly
available online works, document actual deployed reservation signals
and applicable site/service terms; if not under the holder's control,
record the limitation. Verify the complete distributed text, its
SHA-256 and the published notice. A fictional example, an unfilled
template, a README statement or the root MIT grant is not evidence
of MITCRL adoption.

### Authorized stable publication

1. Freeze a proposed v1.0.0 text for each variant. A change to version,
   wording or adoption fields within the reviewed template creates a
   different byte sequence; reviewers must confirm the exact stable
   candidate, not merely the earlier development edition.
2. Obtain and verify the first six gate decisions and candidate-bound
   pre-publication authorization. Keep reviewers and approvals
   independent where required. Resolve every blocker; do not treat a
   passing CI run or a generic GitHub approval as legal sign-off.
3. Build and verify the approved exact commit; use a new and unused
   tag and release name. Confirm all required assets and SHA-256
   checksums before publishing. Do not overwrite or reuse earlier tags.
4. An authorized publisher creates the release separately, without
   exposing write privileges to an unreviewed PR workflow.
5. Download the published assets, verify SHA-256 against the approved
   manifest, verify the release points at the authorized commit and
   check that both license texts and instructions remain intact.
   Where supported, enable immutable releases and verify them with
   [GitHub's release verification tools](https://docs.github.com/en/code-security/how-tos/secure-your-supply-chain/secure-your-dependencies/verify-release-integrity).
   Do not claim a signed attestation or immutable release unless verified.
   Record the publication evidence before declaring v1.0.0 stable.

### Required development chapters

The following 30 chapters identify textual coverage or evidence
requirements. Coverage is not proof of legal effectiveness.

| # | Chapter | Location |
|---:|---|---|
| 1 | Original License Identity | Titles, README |
| 2 | Complete Native License Framework | Both texts, sections 1–8 |
| 3 | Precise Legal Definitions | Sections 1, 3 |
| 4 | Universal Copyright Protection | Sections 1–2, 5 |
| 5 | Complete NoAI Restriction Framework | NoAI section 3 |
| 6 | Complete Selective AI Restriction Framework | Selective AI section 3 |
| 7 | AI Training Restrictions | Section 3 |
| 8 | AI Fine-Tuning Restrictions | Section 3 |
| 9 | AI Inference Restrictions | Section 3 |
| 10 | AI Dataset Restrictions | Section 3 |
| 11 | Synthetic Data Restrictions | Sections 1, 3 |
| 12 | Model Distillation Restrictions | Section 3 |
| 13 | AI Scraping and Crawling Restrictions | Section 3 |
| 14 | Text and Data Mining Rights Reservation | Sections 3–5 |
| 15 | Embedding and RAG Restrictions | Section 3 |
| 16 | AI Evaluation and Benchmark Restrictions | Section 3 |
| 17 | Copyright Management Information Protection | Section 4 |
| 18 | Downstream License Protection | Section 4 |
| 19 | Anti-Circumvention Provisions | Sections 3–4 |
| 20 | Corporate and Third-Party Responsibility | Sections 3–4 |
| 21 | Commercial Use Permissions | Section 2 |
| 22 | Modification and Redistribution Permissions | Sections 2, 4 |
| 23 | License Termination and Reinstatement | Section 6 |
| 24 | Warranty and Liability Provisions | Section 7 |
| 25 | Mandatory Legal Exceptions and Severability | Sections 5, 7 |
| 26 | Universal Single-File License Adoption | Section 8, README |
| 27 | SPDX Identifier and License Compatibility Review | Titles, compatibility matrix |
| 28 | Full Security and Dead Code Audit | SECURITY.md, CI; independent gate open |
| 29 | Independent Legal Review and Publication Verification | Stable release gates open |
| 30 | Verified Stable License Release | Stable release gate open |

### Required legal modules

| # | Module | Location |
|---:|---|---|
| 1 | Copyright Protection | Section 1 |
| 2 | License Grant | Section 2 |
| 3 | NoAI Restrictions | NoAI section 3 |
| 4 | Selective AI Restrictions | Selective AI section 3 |
| 5 | Data Mining Rights Reservation | Sections 3–5 |
| 6 | AI Provider Identification | Selective AI section 3 |
| 7 | Copyright and Attribution Notices | Section 4 |
| 8 | Redistribution and Sublicensing | Sections 2, 4 |
| 9 | Anti-Circumvention | Section 3 |
| 10 | Termination and Reinstatement | Section 6 |
| 11 | Legal Exceptions and Liability | Sections 5, 7 |
| 12 | License Adoption and Verification | Section 8, README, CI |

Permanent criteria: Mandatory Strict Feature Freeze; Single Pull Request
Policy; Zero Fake Functionality; English-Only License Framework; Permanent
Original MITCRL Identity; Universal Single-File License Adoption; Mandatory
Independent Legal Review; Mandatory Security Remediation; Strictly Increasing
Release Versions; Verified License Adoption; Verified Stable License Release;
No Unverified Legal Claims.
