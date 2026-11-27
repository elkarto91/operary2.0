# Local development

Run the project on loopback with a development identity and disposable database. Start with the [README](../README.md#run-locally) for launcher commands.

## Configure the API

For protected product routes, set these environment variables before launching the API:

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | Connection string for the restricted application login, which inherits `operary_app` |
| `OPERARY_OIDC_PUBLIC_KEY_PEM` | Public key used to verify developer tokens |
| `OPERARY_OIDC_ISSUER` | Expected token issuer |
| `OPERARY_OIDC_AUDIENCE` | Expected token audience |

Provision the database with a separate migration login. Set the standard PostgreSQL client variables for the disposable PostgreSQL 16 instance, then run the migration checks and apply migrations from the repository root. Install Python 3 and the PostgreSQL client for this step.

```bash
bash v2/scripts/dev.sh migrate-check
bash v2/scripts/dev.sh migrate
```

In PowerShell run `.\v2\scripts\dev.ps1 migrate-check` and `.\v2\scripts\dev.ps1 migrate`. Use a synthetic tenant, register the issuer and subject as a member of that tenant, and enter its tenant UUID and signed test access token in the browser. The [CI fixture scripts](../v2/db/tests) and [workflow](../.github/workflows/foundation.yml) show how the test database, runtime role, and synthetic actors are set up.

## Verify changes

```bash
bash v2/scripts/dev.sh test
```

On Windows, run `.\v2\scripts\dev.ps1 test`. CI runs the Go tests, frontend tests and build, PostgreSQL migration and role-isolation checks, restore verification, and local launcher smoke checks. [View CI runs](https://github.com/elkarto91/operary2.0/actions).

| Symptom | Check |
| --- | --- |
| The browser cannot reach the UI | Run `status` and `logs`. Confirm port 5174 is available. |
| API health works but protected routes are unavailable | Verify the database and all OIDC settings were present when the API started. |
| The API returns HTTP 401 | Check the token signature, expiry, issuer, and audience. |
| The API returns HTTP 403 | Check membership for the selected tenant and permissions for the site and action. |

Use synthetic fixtures for examples, tests, screenshots, and any public issue. Keep credential values, data exports, and customer records outside this repository and its build inputs.
