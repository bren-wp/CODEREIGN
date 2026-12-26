# MIT + Creator Rights License (MITCRL)

Development version **v0.2.16-dev** · English · Source-available license proposals.

Publisher designation: Brendigo LTD (owner-selected; legal entity status and authority are not independently verified). Official business information: https://brendigo.com.

MITCRL is designed for creators who want royalty-free ordinary use, modification, redistribution and commercial sale while reserving AI-related rights. It consists of two independent consultation texts. Neither is an operative license or an OSI-approved open-source license yet. The repository's existing [MIT grant](LICENSE) is preserved; the proposed terms do not retroactively revoke it.

| Variant | AI activity | Ordinary commercial and noncommercial use |
|---|---|---|
| [MITCRL NoAI](licenses/MITCRL-NoAI/LICENSE) | Excluded for every provider, including local and self-hosted systems | Permitted on stated terms |
| [MITCRL Selective AI](licenses/MITCRL-Selective-AI/LICENSE) | Excluded for identified providers or expressly scoped services/models | Permitted, including for named providers acting outside the restriction |

The proposed rights apply to software, websites, themes, plugins, applications, APIs, documentation, research, databases, photographs, graphics and other protected works, only to the extent the licensor controls the relevant rights. Independent material and third-party rights are unaffected. No patent or trademark grant is implied.

## Adopting a final license

1. Confirm ownership and contributor permissions. Choose exactly one final, approved variant.
2. Fill in the year, rights holder and covered work. For Selective AI, specify the exact entity and any service/model limitation inside LICENSE itself.
3. Put the complete approved text in the project root as LICENSE. Preserve notices in distributions. For media without a project root, attach the license to the work and make its scope clear.
4. Where legally required, publish an appropriate machine-readable reservation for online works; this is separate from the single-file license grant.
5. Keep the chosen version and exclusion list immutable for existing grants. Publish any change for future grants explicitly; prior valid rights remain unaffected.

The consultation drafts are for review only. Do not treat filling in a draft as adoption of the final license. No account, website, generator or extra policy file is needed for the proposed license grant.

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

## Development and acceptance

Single active pull request, strict feature freeze, monotonic versions, no automatic merge. Archived versions and prior valid grants are retained in Git history. Each development package contains the two texts, README and SHA-256 manifest. The stable v1.0.0 release requires independent legal and English-language review, rights-holder authority and adoption verification, name clearance, security review and verified publication. No such independent approvals are claimed.

The 30 development chapters and 12 legal modules below are a coverage map, not certifications. Text coverage is preliminary; legal effectiveness and independent review remain open.

| Chapters | Coverage in the two proposed texts or release process |
|---|---|
| 1–4 Identity, framework, definitions, copyright | Titles, sections 1–2 |
| 5–16 NoAI, selective AI, training, fine-tuning, inference, datasets, synthetic data, distillation, scraping, TDM, embedding/RAG, evaluation | Section 3 of each text |
| 17–20 Notices, downstream protection, circumvention, responsibility | Sections 3–4 |
| 21–24 Commercial use, modification/redistribution, termination/reinstatement, warranty/liability | Sections 2, 4, 6–7 |
| 25–27 Exceptions/severability, single-file adoption, SPDX/compatibility | Sections 5, 7–8; this README |
| 28–30 Security/dead code, independent legal review/publication verification, stable release | SECURITY.md, CI and outstanding release gates |

Legal modules 1–12, respectively: Copyright Protection (1); License Grant (2); NoAI Restrictions (3); Selective AI Restrictions (3); Data Mining Rights Reservation (3–5); AI Provider Identification (Selective AI 3); Copyright and Attribution Notices (4); Redistribution and Sublicensing (2, 4); Anti-Circumvention (3); Termination and Reinstatement (6); Legal Exceptions and Liability (5, 7); License Adoption and Verification (8, README and CI).
