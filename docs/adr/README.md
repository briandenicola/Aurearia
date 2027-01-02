# Architecture Decision Records

This directory holds Architecture Decision Records (ADRs) for the
Aurearia project, using the [Michael Nygard format][nygard]
(Context / Decision / Consequences / Related).

ADRs capture *why* a material design choice was made — the forces
in play at the time, the option chosen, and the trade-offs accepted.
They complement (do not replace) the project constitution at
`.specify/memory/constitution.md`.

## File Naming

`NNNN-kebab-slug.md`, where `NNNN` is a zero-padded, monotonically
increasing integer. **Numbers are immutable once assigned** — even
for deprecated or superseded ADRs.

## Status Lifecycle

```
Proposed ──► Accepted ──► Deprecated
                  │
                  └─────► Superseded by NNNN
```

- **Proposed** — drafted or under review; not governing authority. Local
  preparation does not imply publication or acceptance.
- **Accepted** — merged. Body becomes immutable; only the header
  may be amended (status, supersession link).
- **Deprecated** — no longer applies, but no replacement exists.
- **Superseded by NNNN** — replaced by a later ADR; the superseding
  ADR's `Related` section points back.

## Process

Per Constitution §22 (Amendment Process):

1. Open a PR adding `docs/adr/NNNN-slug.md` with status `Proposed`.
2. Reviewer(s) discuss on the PR thread.
3. Merge promotes status to `Accepted`.
4. If the ADR amends a constitution principle, the constitution's
   revision-history row is updated in the same PR.

Track approval/merge evidence separately from implementation. Correct an index
to match its source header without rewriting an accepted body. Conflicting or
missing approval evidence remains unresolved; do not promote a Proposed record
merely because its code or principle exists. ADR 0019 was accepted through the
owner-approved merge of PR #734 into beta, as recorded in its lifecycle header.

## When to Open an ADR

[Accepted ADR 0024](0024-proportional-governance.md), merged in #828, narrows
the trigger to material architecture under constitution 5.0.0 Principle VIII.
Existing audit obligations and historical reviewer restrictions remain intact.

Required for material constitutional, service/security-boundary, significant
provider/runtime-dependency, semantic-migration or UI-framework decisions.
Routine DTO/query edits do not automatically require an ADR; lesser choices
belong in canonical work. ADR 0024 supersedes conflicting universal triggers
in ADR 0001 without rewriting its accepted body.

## Index

| #    | Title                                                              | Date       | Status   |
|------|--------------------------------------------------------------------|------------|----------|
| 0001 | [Record Architecture Decisions](0001-record-architecture-decisions.md) | 2026-05-28 | Accepted |
| 0002 | [Three-Service Architecture](0002-three-service-architecture.md)   | 2026-05-28 | Accepted |
| 0003 | [JWT Auth with Refresh and WebAuthn](0003-jwt-with-refresh-and-webauthn.md) | 2026-05-28 | Accepted |
| 0004 | [Design Token System](0004-design-token-system.md)                 | 2026-05-28 | Accepted |
| 0005 | [Streamline Constitution Principles](0005-streamline-constitution-principles.md) | 2026-06-09 | Accepted (PR #248) |
| 0006 | [Workflow Contract Regression Gates](0006-workflow-contract-regression-gates.md) | — | Accepted |
| 0007 | [Shared Numista Lookup Boundary](0007-shared-numista-lookup.md)       | 2026-08-11 | Accepted |
| 0008 | [Feature 341 Immutable Public-History Waiver](0008-feature-341-immutable-public-history-waiver.md) | 2026-08-11 | Accepted |
| 0009 | [Nomisma.org Authority Linking for Global Mint Locations](0009-nomisma-authority-linking.md) | 2026-08-14 | Accepted |
| 0010 | [OCRE ODbL 1.0 Automated Coin-Type Provider (Nomisma SPARQL)](0010-ocre-odbl-provider.md) | 2026-08-15 | Accepted |
| 0011 | [Persisted Deep Agentic Coin Identification](0011-deep-agentic-coin-identification.md) | 2026-08-16 | Accepted (PR #626; amended by 0012) |
| 0012 | [Vision-First Deep Identification (Image Hypothesis as Primary Claim Source)](0012-vision-first-deep-identification.md) | 2026-08-16 | Accepted (single-vision-call constraint superseded by 0018) |
| 0013 | [Wishlist Coins May Hold Catalog References](0013-wishlist-coins-may-hold-catalog-references.md) | 2026-08-17 | Accepted (amends Feature 351) |
| 0014 | [Scoped-Worker CSP Isolation for Background-Removal `unsafe-eval`](0014-background-removal-worker-csp-isolation.md) | 2026-08-24 | Accepted |
| 0015 | [Lock Background-Removal Build Assets](0015-lock-background-removal-build-assets.md) | 2026-08-31 | Accepted |
| 0016 | [Go-Owned Durable Coin Copilot State](0016-go-owned-durable-coin-copilot-state.md) | 2026-09-17 | Accepted (PR #732) |
| 0017 | [Coin Copilot Deep Analysis Handoff](0017-coin-copilot-deep-analysis-handoff.md) | 2026-09-18 | Accepted |
| 0018 | [Role-Specific Deep Analysis](0018-role-specific-deep-analysis.md) | 2026-09-19 | Accepted (PR #732) |
| 0019 | [Evidence-Based Agentic Delivery](0019-evidence-based-agentic-delivery.md) | 2026-09-21 | Accepted (PR #734) |
| 0020 | [Browser Speech Recognition for Identification Notes](0020-browser-speech-identification-notes.md) | 2026-10-01 | Accepted (PR #801) |
| 0021 | [Stateless MCP Adapter in the Go API](0021-stateless-mcp-api-adapter.md) | 2026-10-04 | Accepted |
| 0022 | [Validate Once and Promote Verified Content](0022-validate-once-promote-verified-content.md) | 2026-10-16 | Proposed |
| 0023 | [Private Original Attribution-Card Images](0023-private-attribution-card-images.md) | 2026-10-17 | Proposed |
| 0024 | [Proportional Governance](0024-proportional-governance.md) | 2026-10-19 | Accepted |
| 0025 | [OpenAI-Compatible Inference Provider](0025-openai-compatible-provider.md) | 2027-01-02 | Proposed |

[nygard]: https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions
