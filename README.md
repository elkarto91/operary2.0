# Operary 2.0

Operary is an industrial operations prototype. SiteAtlas models sites, equipment and dependencies. Execution tracks operational exceptions through investigation, evidence review and closure. The examples use fictional data.

## Run locally

Install Go (see `v2/go.mod`), Node.js 22+ and npm. From the repository root:

```sh
cd v2
bash scripts/dev.sh up
```

Open http://127.0.0.1:5174 for the UI. The API runs at http://127.0.0.1:8082. Use `bash scripts/dev.sh status`, `logs`, `restart` or `down` to manage the processes. On Windows use `.\scripts\dev.ps1 up` from the same directory.

The default API exposes health checks. Authenticated product routes require PostgreSQL 16, a restricted application role, and a developer OIDC identity. Configure DATABASE_URL, OPERARY_OIDC_PUBLIC_KEY_PEM, OPERARY_OIDC_ISSUER and OPERARY_OIDC_AUDIENCE. Use a disposable database for the migrations and synthetic fixtures exercised by CI.

## Development

The Go API lives in `v2/cmd` and `v2/internal`, database migrations in `v2/db`, and the React application in `v2/web`. Run `bash scripts/dev.sh test` from `v2` for the local test suite. The foundation workflow also tests database isolation, migrations and recovery.

Keep customer records, workbooks and private demo imports outside the public source tree, build context and deployment database. Only synthetic fixtures belong here. See [the license](License.md) for terms.
