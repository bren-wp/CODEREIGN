# Translation review framework — exact draft 4

> Historical/internal reference for the earlier configurable draft and development tooling. The current public license is the separate standalone NoAI consultation text; no application, JSON declaration or CLI is needed for its proposed adoption. See the [current documentation](../README.md).

The English consultation draft is the only original reference text. The 26-language target includes the original English and 25 full translations. Language guides are not full translations. Neither a full translation nor a structurally valid HTML page constitutes legal approval.

The catalog and generated [status ledger](translation-status.json) record every language, exact source SHA-256, full text SHA-256 where present, and independent review status. Do not mark a translation reviewed solely because it exists or passes structural checks. Keep each version immutable; any changes to the English draft require a new version and a new review ledger.

Review each of the nine clauses, including scope, ordinary permissions, downstream notices, all seven AI purposes, separate consent, statutory and existing rights, cure, warranty and versioning. Independent native-language and legal reviewers must confirm exact treatment of defined terms and mandatory law. Record review evidence before updating review status. The publication gate requires reviewed complete translations; do not represent incomplete entries as full.

Use `python3 scripts/translation_status.py` to update the ledger after adding a full informational translation. The test checks the exact source and translated bytes, catalog coverage, and review-state constraints. No external service or executable installation is required to read the license.
