# Architecture

Operary uses a React and TypeScript client, a Go HTTP API, and PostgreSQL. SiteAtlas and Execution use a shared platform site registry. Execution can run for a registered site before the site has a SiteAtlas model.

```mermaid
flowchart TB
    Web["React workspace"] --> API["Go API"]
    API --> Identity["Identity and tenant scope"]
    Identity --> Atlas["SiteAtlas"]
    Identity --> Execution["Execution"]
    Atlas --> Storage["PostgreSQL"]
    Execution --> Storage
```

| Layer | Responsibility | Source |
| --- | --- | --- |
| React and Vite | SiteAtlas, case workflows, and development session UI | [Web source](../v2/web/src) |
| Go HTTP API | Tenant-scoped routes, token verification, and request logging | [Server](../v2/internal/server) |
| Domain services | Site records, dependencies, assertions, investigation, and verification | [Store](../v2/internal/store) |
| PostgreSQL | Registry, domain tables, role grants, and row-level security | [Migrations](../v2/db/migrations) |

## Identity and data boundaries

Protected routes verify a signed token and resolve the actor within the requested tenant. The runtime database role inherits `operary_app` permissions. PostgreSQL policies provide another layer of tenant and site isolation. The developer UI keeps its token in memory.

## SiteAtlas

Industry templates define candidate archetypes and capabilities. A site's recorded structure holds areas, equipment, and technology deployments. A dependency graph and evidence review make it possible to distinguish a proposed relationship from supporting evidence and to preview upstream or downstream impact.

## Execution

```mermaid
flowchart LR
    Event["Source event"] --> Case["Correlated case"] --> Work["Investigation and work"]
    Work --> Verify["Independent review"] --> Close["Closure"]
    Simulated["Simulated external obligations"] --> Verify
```

The case workflow tracks source event replay, work evidence, handovers, and external obligation observations. Review and closure require distinct actors. Integration fixtures simulate sources and outcomes inside a disposable test database.
