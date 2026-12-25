# Security
Report suspected vulnerabilities privately to the repository maintainer; do not publish secrets or exploitable details in public issues. No telemetry or network access in the initial CLI. Treat input as untrusted. Do not claim zero vulnerabilities or stable production readiness without evidence.

Current controls: strict UTF-8 JSON up to 64 KiB, duplicate/unknown fields rejected, exact work/policy digest, strict NoAI profile checks and detached consent signature verification. Trust keys must be independently sourced. NoAI is a declared restriction, not a network firewall. Independent review, verified current dependencies, signed releases and all remaining security gates are pending.
