# MIT + Creator Rights License (MITCRL)

Development version **v0.2.17-dev** · English · Source-available license proposals.

Publisher designation: Brendigo LTD (owner-selected; legal entity status and authority are not independently verified). Official business information: https://brendigo.com.

MITCRL is designed for creators who want royalty-free ordinary use, modification, redistribution and commercial sale while reserving AI-related rights. It consists of two independent consultation texts. Neither is an operative license; the proposed purpose and provider restrictions are inconsistent with the Open Source Definition. The repository's existing [MIT grant](LICENSE) is preserved; the proposed terms do not retroactively revoke it.

| Variant | AI activity | Ordinary commercial and noncommercial use |
|---|---|---|
| [MITCRL NoAI](licenses/MITCRL-NoAI/LICENSE) | Excluded for every provider, including local and self-hosted systems | Permitted on stated terms |
| [MITCRL Selective AI](licenses/MITCRL-Selective-AI/LICENSE) | Excluded for identified providers or expressly scoped services/models | Permitted, including for named providers acting outside the restriction |

The proposed rights apply to software, websites, themes, plugins, applications, APIs, documentation, research, databases, photographs, graphics and other protected works, subject to existing component licenses and distribution requirements, only to the extent the licensor controls the relevant rights. Independent material and third-party rights are unaffected. No patent or trademark grant is implied. Nonwaivable moral rights and independently applicable privacy and personality rights remain unaffected.

## Adopting a final license

1. Confirm ownership and contributor permissions. Choose exactly one final, approved variant.
2. Fill in the year, rights holder and covered work. For Selective AI, specify the exact entity and any service/model limitation inside LICENSE itself.
3. Put the complete approved text in the project root as LICENSE. Preserve notices in distributions. For media without a project root, attach the license to the work and make its scope clear.
4. Where legally required, publish an appropriate machine-readable reservation for online works; this is separate from the single-file license grant.
5. Keep the chosen version and exclusion list immutable for existing grants. Publish any change for future grants explicitly; prior valid rights remain unaffected.

For photographs, graphics, research, databases and other non-code material, the proposed grant expressly includes display, performance, public communication, database extraction and reutilization where the holder controls those rights. The consultation drafts are for review only. Do not treat filling in a draft as adoption of the final license. No account, website, generator or extra policy file is needed for the proposed license grant.

### Selective AI example (fictional entities)

```text
Copyright (c) 2026 Example Author
Covered Work: Example Project, version 1.0
Excluded Providers: Example AI Ltd (all AI activities);
    Sample Systems Inc (only its Sample Assistant service)
```

Name exact legal entities, not just brands. An optional service or model limitation narrows the exclusion; expressly state if a named model is excluded irrespective of host. Independent offline tools are allowed unless the defined exclusion applies. Do not leave an empty or ambiguous list.

## Practical scope

Ordinary compilation, non-AI execution, manual editing, distribution and sales are proposed permitted uses. AI training, fine-tuning, prompt/context ingestion, inference, dataset construction (including protected synthetic examples), scraping for AI, embeddings/RAG, benchmarks and model distillation fall inside the AI activity definition. NoAI excludes all such licensed activities; Selective AI excludes them only within its specified scope. Independent legal permissions and statutory exceptions remain separate. Merely running software that does not exercise a controlled right may not require a copyright license.

## Legal boundaries and compatibility

- [Directive (EU) 2019/790, Articles 3, 4 and 7](https://eur-lex.europa.eu/eli/dir/2019/790/oj): scientific-research mining by qualifying institutions with lawful access has mandatory protection under Article 3; Article 4 permits certain other mining unless rights have been appropriately reserved. Article 7 protects Article 3 against contrary contractual terms. Not every AI act is necessarily text and data mining.
- [Croatian Copyright and Related Rights Act, Articles 187–188](https://narodne-novine.nn.hr/clanci/sluzbeni/2021_10_111_1941.html): qualifying research exceptions cannot be contracted away; Article 188(5) requires machine-readable reservation for protected content publicly accessible online, including metadata and relevant website/service terms. A plain LICENSE alone may be insufficient. For Selective AI, reserve relevant rights appropriately and separately grant the allowed purposes; the effectiveness of scoped reservations requires review.
- [WIPO Copyright Treaty, Articles 10–12](https://www.wipo.int/edocs/pubdocs/en/wipo_pub_226.pdf): national exceptions, technology measures and rights-management information are subject to applicable implementing law; no automatic international remedy is asserted.
- MIT and other permissively licensed components retain their notices and grants. MITCRL cannot remove permissions already granted under MIT. GPL-family licenses generally do not permit added downstream restrictions on covered combined works; do not relicense third-party GPL code under MITCRL. Separate components and dual licensing need case-specific review. An unrestricted alternative grant may independently authorize AI use.
- Purpose/provider restrictions are inconsistent with the [Open Source Definition](https://opensource.org/osd); neither variant is presented as OSI open source. Proposed LicenseRef identifiers are custom references, not official SPDX list entries. Record the exact adopted text and provider selection in SPDX records using locally unique identifiers ([SPDX specification](https://spdx.github.io/spdx-spec/v2.3.1/other-licensing-information-detected/)).
- License conditions apply to controlled rights, not unprotected facts or ideas; limits, enforceability, competition law, personal-data obligations, remedies and conflicts of law depend on circumstances and jurisdiction. No guaranteed legal or technical prevention is claimed.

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
and a SHA-256 manifest. The consultation texts in this candidate are draft 5.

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
| English-language review | Independent proofreading of both exact final texts and adoption instructions | OPEN |
| Identity and publisher | Evidence of authority to publish, legal entity designation and name clearance; no assumed corporate registration | OPEN |
| Security acceptance | Independent review of the workflow, pinned dependencies, integrity and secret checks, release procedure and remediation findings | OPEN |
| Publication | Approved exact commit, unique increasing tag, both finalized texts, verified archive and matching checksums, release page and downloaded bytes verified | OPEN |

An adoption simulation is not an actual legal grant. A declaration by a
repository maintainer alone is not independent review. An approving reviewer
must identify scope, date, exact digest/commit, findings, resolution of blockers
and approval decision. Keep private personal or privileged documents out of
public Git history; retain a verifiable reference and nonconfidential summary.

No stable v1.0.0 publication is allowed until every gate is closed with evidence.
CI intentionally produces development artifacts only; release publication is a
separate authorized action, never an automatic merge.

### Required development chapters

The following 30 chapters identify preliminary textual coverage or evidence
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
