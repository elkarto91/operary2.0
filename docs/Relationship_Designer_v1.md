# Canonical relationship designer v1

The designer is tenant-admin-only. It records a proposed relationship or entity classification, not a measured, installed or verified fact. The current application tables and existing graph/impact views remain unchanged. A candidate's type revision is fixed when created; revising a type creates an append-only definition revision rather than rewriting old candidates.

## Workspace

1. Create a type definition with a stable uppercase code, label, constrained canonical endpoint kinds (or any), and up to 24 typed property definitions. Entity types specify one existing canonical base kind; relationship types constrain source and target kinds.
2. Find an existing canonical entity by its label or stable entity key. Search covers only the selected tenant's live canonical projection, not staged reference rows.
3. Select the desired relationship definition revision, specify directed or bidirectional relationship, target/transition/reported-as-is state, required purpose, protocol, payload, frequency, security boundary, owner and evidence reference. Unprovided optional fields are unknown; no missing value is inferred.
4. Optional validity uses UTC timestamps. The UI supplies dates at UTC midnight; the end is exclusive and must be after the start when both are present.
5. Supply any required properties using text, number or boolean fields. Unknown keys, mismatched value types, absent required values and duplicate schema keys are rejected.
6. Save. The register returns `candidate` and `unverified`; it retains endpoint labels and type revision. A later missing endpoint is shown explicitly. Saving a type does not create a live entity; saving a classification does not change canonical identity. Saving a relationship does not create an installed graph edge, trigger an automated process or release a case.

## API routes

All routes use the existing verified bearer-token/tenant selection and tenant-admin checks inside the scoped transaction.

- `GET /api/v2/canonical/designer`: latest 200 definitions and newest 100 relationship and classification candidates; each collection carries a partial flag.
- `GET /api/v2/canonical/designer/endpoints?q=&kind=&after=`: stable-key-ordered endpoint search, up to 100 rows with next cursor and partial flag. A change between pages can affect a live result; this is not a historical snapshot.
- `POST /api/v2/canonical/designer/types`: append definition revision with expected revision (0 for new, current revision for update). Duplicate or stale revision returns conflict.
- `POST /api/v2/canonical/designer/relationships`: append candidate against exact type code/revision and existing endpoint keys.
- `POST /api/v2/canonical/designer/classifications`: append classification candidate using the same exact type revision semantics.

## Data boundary

Migration 0024 creates three separate, tenant-scoped append-only tables with forced RLS. An authenticated tenant admin can read and append types and candidates. The runtime SQL role has no UPDATE or DELETE grant on these tables. Triggers validate endpoint existence/type and properties within the candidate insertion statement. Canonical entities are a security-invoker union view, so a native foreign key cannot target that view; past candidate records are immutable even if an endpoint subsequently leaves the projection.

No source payloads, proprietary data, credentials or customer-specific configurations are included. Interface endpoint IDs, references and security boundaries are descriptive metadata only. A later authorized adoption/approval workflow must establish evidence and explicit authority before any relationship becomes part of actual architecture; this increment does not implement that adoption.
