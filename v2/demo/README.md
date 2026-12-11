# Run Operary with a local workbook

Run this from the root of the Operary 2.0 checkout on Windows. Install Docker Desktop, open it once to complete setup, and select Linux containers. The launcher can find the Docker CLI in the standard install folders and start Docker Desktop on subsequent runs.

Keep the workbook outside all Git checkouts. Supply your own compatible workbook to the launcher.

```powershell
.\v2\demo\Start-Demo.ps1 -DemoPath "$env:USERPROFILE\Downloads\Operary_Demo.xlsx"
```

The launcher builds the application, applies PostgreSQL migrations, imports the workbook and opens the browser at `http://127.0.0.1:5175` with a 24-hour local session. The workbook is mounted read-only. PostgreSQL stays on the Docker network. Open **Estate** for imported organisations, hierarchy, and site assignments, or **Sites & capabilities** for a site-only workbook.

Run the same command after restarting or when the token expires. An existing database is reused and existing identifiers are skipped. To stop the containers and keep the database, run:

```powershell
.\v2\demo\Start-Demo.ps1 -Stop
```

## Generate the fictional FMCG workbook

Generate the 12-site Alder & Vale estate from the public fixture. It includes 60 areas, 36 equipment records, 144 deployments, and 144 same-site relationships.

```powershell
python -m pip install openpyxl
python .\v2\demo\create_sample_workbook.py "$env:USERPROFILE\Downloads\Operary_FMCG_Demo_Estate.xlsx"
.\v2\demo\Start-Demo.ps1 -DemoPath "$env:USERPROFILE\Downloads\Operary_FMCG_Demo_Estate.xlsx"
```

## Workbook format and validation

Use an `.xlsx` file with the `Import_Control` worksheet and `DISPOSABLE_PRIVATE_DEMO` in cell B2. Import tables have a row of named columns and an `IMPORT` column. See the [importer schema](../scripts/import_demo_workbook.py) for exact worksheet and column names.

| Worksheet | Contents |
| --- | --- |
| `Sites` | Site register using the demo naming convention |
| `Synthetic_Areas`, `Synthetic_Equipment`, `Synthetic_Deployments` | Site inventory |
| `Synthetic_Relationships` | Same-site relationships |
| `Estate_Industries`, `Estate_Organisations`, `Estate_Levels`, `Estate_Units`, `Estate_Assignments` | Optional estate hierarchy |

For the local Docker launcher, marking any rows `YES` selects the marked rows only. With all rows marked `NO`, the launcher loads the eligible demo rows. For an explicit opt-in dry run, install `openpyxl` and run:

```powershell
python .\v2\scripts\import_demo_workbook.py --workbook "$env:USERPROFILE\Downloads\Operary_Demo.xlsx" --dry-run
```

The standalone importer reports only rows marked `YES` during a dry run and requires a scoped token and disposable tenant confirmation to apply changes.
