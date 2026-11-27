![Operary 2.0 — Site intelligence and exception management](docs/media/operary-cover.png)

[![Foundation checks](https://github.com/elkarto91/operary2.0/actions/workflows/foundation.yml/badge.svg?branch=main)](https://github.com/elkarto91/operary2.0/actions/workflows/foundation.yml)
[![Public file checks](https://github.com/elkarto91/operary2.0/actions/workflows/public-files.yml/badge.svg?branch=main)](https://github.com/elkarto91/operary2.0/actions/workflows/public-files.yml)
[![License](https://img.shields.io/badge/license-proprietary-293e54)](License.md)

Operary brings industrial site context and operational exception workflows into one workspace. An engineer can see where equipment fits, explore the impact of a proposed change, and follow how an exception moves from a source event through investigation and independent verification.

| Workspace | What you can do |
| --- | --- |
| **SiteAtlas** | Classify sites, register areas and equipment, map technical dependencies, review evidence, and preview change impact. |
| **Execution** | Correlate simulated events into cases, assign work, capture handovers and evidence, track simulated external obligations, and verify case closure. |

## Inside the workspace

![SiteAtlas overview showing fictional facilities, site archetypes, and capabilities](docs/media/siteatlas.webp)

*SiteAtlas with three fictional facilities. The screenshots use stubbed API responses.*

![Execution showing simulated event intake and the Resolution Case register](docs/media/execution.webp)

*Execution with a simulated source event form and a synthetic case register.*

## Run locally

Install **Go 1.23+**, **Node.js 22+**, and npm. From a clone of this repository:

| Shell | Start | Check |
| --- | --- | --- |
| PowerShell | `.\v2\scripts\dev.ps1 up` | `.\v2\scripts\dev.ps1 status` |
| Bash | `bash v2/scripts/dev.sh up` | `bash v2/scripts/dev.sh status` |

Open the [web app](http://127.0.0.1:5174) and check [API health](http://127.0.0.1:8082/healthz). The launchers also support `logs`, `restart`, and `down`.

The default launch opens the web shell and serves health endpoints. To exercise the protected workspaces, configure a disposable PostgreSQL 16 database and a development OIDC identity. See [local setup](docs/development.md).

## Read the repo

- [Architecture](docs/architecture.md) covers domain boundaries, authorization, and the lifecycle from source event to closure.
- [Local development](docs/development.md) covers database setup, local checks, and troubleshooting.
- [Security policy](SECURITY.md) covers private vulnerability reporting.
- [License](License.md) sets the terms for this public showcase.

**Status** · Development preview using synthetic examples. The API binds to loopback, browser authentication uses manual developer token entry, and external system responses are simulated. Production use requires an approved identity flow, deployment and operations controls, and independently validated connector contracts.
