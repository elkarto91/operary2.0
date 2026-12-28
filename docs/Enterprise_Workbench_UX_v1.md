# Operary enterprise workbench UX v1

This frontend increment layers operational navigation and a denser review experience on the canonical workspace. Palatino headings retain the Operary brand; operational controls use a system UI face for legibility. The existing colour palette, contracts, site permissions and backend write paths are unchanged.

## Design principles

- **Truth before decoration.** The overview derives counts from the returned SiteAtlas site records and published industry catalogue. It does not invent health, savings, verified installation, or AI scores.
- **Workspaces by authority.** Evidence, candidate design, recorded graph, and Execution are different. Navigation does not imply promotion or release. A verified tenant-admin profile permits canonical workspace navigation; backend authorization remains mandatory.
- **Inspect rather than guess.** Stable source keys and revisions remain visible. Candidate registers get a dedicated view with filtering over loaded results and clear partial indicators.
- **Scope before conclusions.** Graph scope badges distinguish complete explicit site scope from a filtered/partial neighborhood. The inspector makes evidence state visible beside the canvas. An impact preview remains a bounded directed dependency query, not an inferred plant impact.
- **Operator-friendly controls.** Compact sticky navigation, native keyboard command palette (Ctrl/Cmd+K), responsive panels, explicit tab labels, focusable map nodes, zoom and fit controls; no token persistence or hidden remote workspace search.

## Screens

1. Overview: returned site/deployment counts, reference archetype distribution, and four actionable workspaces.
2. Organisation estate: existing configurable hierarchy, site/group navigation, and compact local UI styling.
3. Source & record register: automatically opens the first available staged batch, retains exact lineage and explicit local-only validation; additional import precheck remains a browser-local action.
4. Relationship designer: versioned types, proposals and a dedicated loaded candidate register. Records carry candidate/unverified status; no installed link is created.
5. Site graph: compact scope controls, collapsible filters, side-by-side map/record inspector, explicit neighborhood expansion and display zoom. The map still uses bounded domain lanes; larger scopes should use the link register or focus.

## Acceptance and deployment

Run `npm test` and `npm run build` from `v2/web`. No additional backend migration or database dependency is introduced by this UI increment. The canonical workspace migrations 0021–0025 are still prerequisites.

The UX is demonstrated using the repository's fictional Alder & Vale estate and a privately staged public DEXPI reference. Sample site counts and records are from the disposable authenticated API, not a live plant. Screenshots are review artifacts, not included in the public repository. Hosted CI and deployment approval are separate from the local UX rehearsal.
