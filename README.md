<h1 align="center">Operary 2.0</h1>

<p align="center"><strong>Model the plant. Resolve the exception. Prove the outcome.</strong></p>

<p align="center">
  <a href="#follow-an-exception">See the workflow</a> ·
  <a href="#what-operary-can-do">Explore the platform</a> ·
  <a href="#run-locally">Run locally</a> ·
  <a href="docs/architecture.md">Architecture</a>
</p>

![Operary 2.0. Industrial operations intelligence from site context to verified closure.](docs/media/operary-industrial.jpg)

**When a packaging line stops, an event tells you what tripped. Operary helps a team answer what depends on it, who owns the response, and what evidence is needed to close the case.** It combines a model of the industrial estate, structured incident work, and independent verification in one Go, PostgreSQL, and React application.

## Follow an exception

Imagine a fictional packaging line starts rejecting labels during a changeover.

1. **Register the event.** Correlate simulated source messages into a resolution case. Replay a source event without creating a duplicate case.
2. **Trace the dependencies.** Inspect the line's equipment and technology relationships. Preview upstream or downstream change impact and see where supporting evidence is incomplete.
3. **Run the investigation.** Record hypotheses, assign work, attach evidence, and have the incoming shift accept the handover.
4. **Verify and close.** Track simulated quality and maintenance obligations and their observed revisions. An independent reviewer evaluates the evidence, then a different authorized actor closes the case.

## What Operary can do

| Capability | What the platform supports |
| --- | --- |
| **Industrial estate modeling** | Publish versioned industry templates and map sites, production areas, equipment, and technology deployments. |
| **Dependency and change impact** | Build relationship graphs, trace affected dependencies in either direction, and save change assessments. |
| **Evidence governance** | Import assertion batches, review supporting records, and accept or reject individual claims. |
| **Event and case management** | Ingest simulated events, correlate recurring conditions, investigate cases, review replays, and surface case trends. |
| **Operational coordination** | Track work and evidence, record shifts, and require explicit acceptance of handovers. |
| **Verified closure** | Keep a history of simulated CMMS and QMS observations, apply verification gates, and separate review from closure. |
| **Platform controls** | Signed developer identities, tenant and site authorization, PostgreSQL row-level security, and a tested outbox with leases, retries, and dead-letter handling. |

## See the product

### Industrial estate and dependencies

![Operary estate dashboard showing fictional sites, archetypes, capabilities, and recorded deployments](docs/media/estate-dashboard.jpg)

*SiteAtlas gives engineering teams a shared view of sites and their recorded structure.*

### Operational exceptions and case work

![Operary exception workspace showing simulated event intake and a resolution case register](docs/media/exception-workspace.jpg)

*Execution links correlated events to the work, evidence, and decisions needed to close a case.*

The screenshots show the running frontend with fictional fixtures and stubbed API responses.

## Run locally

Install **Go 1.23+**, **Node.js 22+**, and npm. Run the launcher from a clone of this repository.

**Windows PowerShell**

```powershell
.\v2\scripts\dev.ps1 up
```

**Bash**

```bash
bash v2/scripts/dev.sh up
```

Open the [web workspace](http://127.0.0.1:5174/) and select **Try the demo** to follow the fictional packaging-line case. The walkthrough runs in the browser and uses no tenant, token, or database. Check [API health](http://127.0.0.1:8082/healthz) when running the API. Use `status`, `logs`, `restart`, and `down` to manage the local processes. To use protected features, follow [local development setup](docs/development.md) for a disposable PostgreSQL 16 database and a developer OIDC identity.

### Open an estate workbook locally

Use the [Docker workbook launcher](v2/demo/README.md) to open your own compatible workbook in the authenticated SiteAtlas workspace. The Estate view supports configurable hierarchy, site search, and nine architecture perspectives. Open a site to explore its inventory, relationship map, evidence, and change planning.

> **Development preview.** This repository uses synthetic data and simulated external integrations. The API binds to loopback and the browser uses manual developer token entry.

[![Foundation checks](https://github.com/elkarto91/operary2.0/actions/workflows/foundation.yml/badge.svg?branch=main)](https://github.com/elkarto91/operary2.0/actions/workflows/foundation.yml)
[![Public file checks](https://github.com/elkarto91/operary2.0/actions/workflows/public-files.yml/badge.svg?branch=main)](https://github.com/elkarto91/operary2.0/actions/workflows/public-files.yml)

[Architecture](docs/architecture.md) · [Development guide](docs/development.md) · [Security policy](SECURITY.md) · [License](License.md)

### Canonical data model

See [canonical data contract v1](docs/Canonical_Data_Contract_v1.md) for the additive migration, reference-only import, and staged rollout.

- [Canonical workspace incremental implementation](docs/Canonical_Workspace_v1.md): explorer, candidate relationship design, and scoped graph navigation.

- [Enterprise workbench UX](docs/Enterprise_Workbench_UX_v1.md): navigation, operational overview, review panels, role-aware access and focused graph inspection.
