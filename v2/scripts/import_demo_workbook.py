#!/usr/bin/env python3
"""Opt-in private XLSX -> authenticated SiteAtlas demo importer.

The workbook remains on the operator's computer. The script does not publish,
upload or commit the workbook and refuses public API hosts and production flags.
Requires: pip install openpyxl (run locally, not in the public CI fixture).
"""
from __future__ import annotations

import argparse
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request
import uuid
from pathlib import Path

DEMO_CODE = re.compile(r"^DEMO-[A-Z0-9-]{3,60}$")
HEADERS = {
    "Sites": {"IMPORT", "site_code", "display_name", "primary_type_code", "capabilities_csv",
              "evidence_class", "is_real_asset_inventory"},
    "Synthetic_Areas": {"IMPORT", "site_code", "code", "name", "kind", "parent_code"},
    "Synthetic_Deployments": {"IMPORT", "site_code", "instance_code", "category", "vendor",
                              "family", "model", "version", "area_code", "evidence_state"},
}

OPTIONAL_HEADERS = {
    "Estate_Industries": {"IMPORT", "code", "name"},
    "Estate_Organisations": {"IMPORT", "code", "name", "industry_code"},
    "Estate_Levels": {"IMPORT", "organisation_code", "code", "name"},
    "Estate_Units": {"IMPORT", "organisation_code", "level_code", "parent_code", "code", "name"},
    "Estate_Assignments": {"IMPORT", "site_code", "organisation_code", "unit_code"},
    "Synthetic_Equipment": {"IMPORT", "site_code", "area_code", "code", "name", "kind"},
    "Synthetic_Relationships": {
        "IMPORT", "site_code", "from_kind", "from_code", "to_kind", "to_code", "relation", "evidence_ref",
    },
}
RELATIONS = {"DEPENDS_ON", "CONNECTS_TO", "HOSTS", "SENDS_DATA_TO", "SUPPORTS_OPERATION", "LOCATED_AT"}
KINDS = {"equipment", "deployment"}


def read_workbook(book, *, enable_all_if_none=False):
    if "Import_Control" not in book or book["Import_Control"]["B2"].value != "DISPOSABLE_PRIVATE_DEMO":
        raise ValueError("Workbook lacks an approved private disposable demo scope")
    sheets = dict(HEADERS)
    sheets.update({sheet: columns for sheet, columns in OPTIONAL_HEADERS.items() if sheet in book})
    groups = {name: table(book, name, columns) for name, columns in sheets.items()}
    if enable_all_if_none and not any(groups.values()):
        groups = {
            name: table(book, name, columns, include_default=True)
            for name, columns in sheets.items()
        }
    validate(*(groups[name] for name in HEADERS))
    for name in ("Estate_Assignments", "Synthetic_Equipment", "Synthetic_Relationships"):
        for row in groups.get(name, []):
            if not DEMO_CODE.fullmatch(row["site_code"]):
                raise ValueError(f"{name} row {row['_line']}: a DEMO site code is required")
            if name == "Synthetic_Relationships" and (
                row["from_kind"] not in KINDS or row["to_kind"] not in KINDS
                or row["relation"] not in RELATIONS or len(row["evidence_ref"]) > 500
            ):
                raise ValueError(f"{name} row {row['_line']}: invalid relation metadata")
    return groups


def private_endpoint(base: str) -> str:
    u = urllib.parse.urlparse(base)
    if u.scheme not in {"http", "https"} or not u.hostname or u.username or u.password:
        raise ValueError("Use an explicit http(s) URL without credentials")
    host = u.hostname.lower()
    if host not in {"127.0.0.1", "::1"}:
        raise ValueError("Use a numeric loopback address for this private demo")
    if u.path not in {"", "/"} or u.query or u.fragment:
        raise ValueError("Use origin URL only")
    return base.rstrip("/")

def table(workbook, name, required_columns, *, include_default=False):
    if name not in workbook.sheetnames:
        raise ValueError(f"Missing worksheet: {name}")
    sheet = workbook[name]
    sheet.reset_dimensions()  # Some exported workbooks advertise truncated ranges.
    rows = sheet.iter_rows(values_only=True)
    columns = [str(x).strip() if x is not None else "" for x in next(rows, ())]
    if not required_columns.issubset(columns):
        raise ValueError(f"Worksheet {name} missing columns: {sorted(required_columns - set(columns))}")
    result = []
    for row_number, values in enumerate(rows, start=2):
        data = {name: values[index] if index < len(values) else None for index, name in enumerate(columns)}
        flag = str(data.get("IMPORT", "NO")).strip().upper()
        if flag != "YES" and not (include_default and flag in {"NO", "NONE", ""} and (data.get("site_code") or data.get("code"))):
            continue
        data = {k: str(v).strip() if v is not None else "" for k, v in data.items()}
        data["_line"] = row_number
        result.append(data)
    return result

def validate(sites, areas, deployments):
    site_codes = set()
    for row in sites:
        code = row["site_code"].upper()
        if not DEMO_CODE.fullmatch(code) or not row["display_name"].upper().endswith("DEMO"):
            raise ValueError(f"Sites row {row['_line']}: DEMO-only code and name ending DEMO required")
        if row["is_real_asset_inventory"].upper() != "NO":
            raise ValueError(f"Sites row {row['_line']}: real asset inventory cannot be loaded by this tool")
        if row["evidence_class"] != "PUBLIC_REFERENCE_PLUS_SYNTHETIC":
            raise ValueError(f"Sites row {row['_line']}: evidence must be synthetic public-reference")
        if not row["primary_type_code"]:
            raise ValueError(f"Sites row {row['_line']}: primary type code missing")
        if code in site_codes:
            raise ValueError(f"Duplicate enabled site code: {code}")
        site_codes.add(code)
    area_codes = set()
    for row in areas:
        key = (row["site_code"], row["code"])
        if not DEMO_CODE.fullmatch(row["site_code"]) or key in area_codes:
            raise ValueError(f"Invalid or duplicate area reference at row {row['_line']}")
        area_codes.add(key)
    deploy_codes = set()
    for row in deployments:
        key = (row["site_code"], row["instance_code"])
        if not DEMO_CODE.fullmatch(row["site_code"]) or key in deploy_codes:
            raise ValueError(f"Invalid or duplicate deployment at row {row['_line']}")
        if row["evidence_state"].upper() != "UNVERIFIED" or row["vendor"] != "SyntheticVendor":
            raise ValueError(f"Deployments row {row['_line']}: only fabricated, unverified technology accepted")
        deploy_codes.add(key)

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise ValueError("Redirects are disabled for private demo imports")

class API:
    def __init__(self, base, token, tenant):
        self.base, self.token, self.tenant = base, token, tenant
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())

    def call(self, method, path, data=None):
        url = self.base + path
        body = None if data is None else json.dumps(data).encode("utf-8")
        request = urllib.request.Request(
            url, method=method, data=body,
            headers={"Authorization": "Bearer " + self.token,
                     "X-Operary-Tenant": self.tenant,
                     "Content-Type": "application/json", "Accept": "application/json"},
        )
        try:
            with self.opener.open(request, timeout=15) as response:
                return json.load(response)
        except urllib.error.HTTPError as exc:
            raise RuntimeError(f"Private demo API rejected {method} {path} (HTTP {exc.code}). "
                               "Check tenant actor, published type, demo data and permissions.") from exc

def execute(api, groups):
    sites, areas, deployments = (groups[name] for name in HEADERS)
    equipment = groups.get("Synthetic_Equipment", [])
    relationships = groups.get("Synthetic_Relationships", [])
    existing = {row["code"]: row["id"] for row in api.call("GET", "/api/v2/siteatlas/sites")}
    for row in sites:
        code = row["site_code"]
        if code not in existing:
            created = api.call("POST", "/api/v2/siteatlas/sites", {
                "code": code, "name": row["display_name"],
                "primary_type_code": row["primary_type_code"],
                "capabilities": [x.strip() for x in row["capabilities_csv"].split(",") if x.strip()],
            })
            existing[code] = created["id"]
    cache = {}
    for code in sorted({x["site_code"] for x in areas + deployments + equipment + relationships}):
        if code not in existing:
            raise ValueError(f"Site {code} must already exist or be enabled for import")
        site_id = existing[code]
        structure = api.call("GET", f"/api/v2/siteatlas/sites/{urllib.parse.quote(site_id)}/structure")
        cache[code] = {
            "site_id": site_id,
            "areas": {a["code"]: a["id"] for a in (structure["areas"] or [])},
            "equipment": {item["code"]: item["id"] for item in (structure["equipment"] or [])},
            "deployments": {d["instance_code"]: d["id"] for d in (structure["deployments"] or [])},
        }
    # Areas are created first and may refer to an already loaded parent code.
    for row in areas:
        target = cache[row["site_code"]]
        if row["code"] in target["areas"]:
            continue
        parent = row["parent_code"]
        if parent and parent not in target["areas"]:
            raise ValueError(f"Area parent {parent} has not been imported (row {row['_line']})")
        created = api.call("POST", f"/api/v2/siteatlas/sites/{target['site_id']}/areas", {
            "code": row["code"], "name": row["name"], "kind": row["kind"],
            "parent_id": target["areas"].get(parent) if parent else None,
        })
        target["areas"][row["code"]] = created["id"]
    for row in equipment:
        target = cache[row["site_code"]]
        if row["code"] in target["equipment"]:
            continue
        area_id = target["areas"].get(row["area_code"])
        if not area_id:
            raise ValueError(f"Equipment row {row['_line']}: area must exist")
        created = api.call("POST", f"/api/v2/siteatlas/sites/{target['site_id']}/equipment", {
            "code": row["code"], "name": row["name"], "kind": row["kind"], "area_id": area_id,
        })
        target["equipment"][row["code"]] = created["id"]
    for row in deployments:
        target = cache[row["site_code"]]
        if row["instance_code"] in target["deployments"]:
            continue
        if row["area_code"] not in target["areas"]:
            raise ValueError(f"Deployment row {row['_line']}: no imported area {row['area_code']}")
        equipment_code = row.get("equipment_code", "")
        equipment_id = target["equipment"].get(equipment_code)
        if equipment_code and not equipment_id:
            raise ValueError(f"Deployment row {row['_line']}: equipment must exist")
        created = api.call("POST", f"/api/v2/siteatlas/sites/{target['site_id']}/deployments", {
            "instance_code": row["instance_code"], "category": row["category"],
            "vendor": row["vendor"], "family": row["family"], "model": row["model"],
            "version": row["version"], "area_id": target["areas"][row["area_code"]],
            "equipment_id": equipment_id,
        })
        target["deployments"][row["instance_code"]] = created["id"]
    import_relationships(api, cache, relationships)
    import_estate(api, groups)


def import_relationships(api, cache, rows):
    site_edges = {}
    for row in rows:
        target = cache[row["site_code"]]
        site = target["site_id"]
        prefix = f"/api/v2/siteatlas/sites/{site}"
        if site not in site_edges:
            graph = api.call("GET", prefix + "/graph")
            nodes = {node["id"]: node["entity_id"] for node in graph["nodes"]}
            site_edges[site] = {
                (nodes.get(edge["from"]), nodes.get(edge["to"]), edge["relation"], edge["evidence_ref"])
                for edge in graph["edges"]
            }
        endpoints = {
            side: target["equipment" if row[f"{side}_kind"] == "equipment" else "deployments"].get(row[f"{side}_code"])
            for side in ("from", "to")
        }
        if not all(endpoints.values()):
            raise ValueError(f"Synthetic_Relationships row {row['_line']}: both endpoints must exist at the site")
        key = (endpoints["from"], endpoints["to"], row["relation"], row["evidence_ref"])
        if key not in site_edges[site]:
            api.call("POST", prefix + "/relationships", {
                "from_kind": row["from_kind"], "from_id": endpoints["from"],
                "to_kind": row["to_kind"], "to_id": endpoints["to"],
                "relation": row["relation"], "evidence_ref": row["evidence_ref"],
            })
            site_edges[site].add(key)


def import_estate(api, groups):
    kinds = ("industries", "organisations", "levels", "units")
    sheets = {kind: groups.get("Estate_" + kind.title(), []) for kind in kinds}
    assignments = groups.get("Estate_Assignments", [])
    if not assignments and not any(sheets.values()):
        return
    prefix = "/api/v2/siteatlas/estate"
    current = api.call("GET", prefix)
    by_code = {
        kind: {(row.get("organisation_id"), row["code"]): row for row in current[kind]}
        for kind in kinds
    }

    def find(kind, code, organisation=None):
        row = by_code[kind].get((organisation, code))
        if not row:
            raise ValueError(f"Estate {kind}: no matching record for {code}")
        return row["id"]

    for kind in kinds:
        for row in sheets[kind]:
            data = {"code": row["code"], "name": row["name"]}
            if kind == "organisations":
                data["industry_id"] = find("industries", row["industry_code"])
            if kind in ("levels", "units"):
                data["organisation_id"] = find("organisations", row["organisation_code"])
            if kind == "units":
                organisation = data["organisation_id"]
                data["level_id"] = find("levels", row["level_code"], organisation)
                if row["parent_code"]:
                    data["parent_id"] = find("units", row["parent_code"], organisation)
            key = (data.get("organisation_id"), row["code"])
            prior = by_code[kind].get(key)
            if not prior:
                created = api.call("POST", f"{prefix}/{kind}", data)
                by_code[kind][key] = {**data, **created}
            elif any(prior.get(field) != value for field, value in data.items()):
                raise ValueError(f"Estate {kind}: {row['code']} conflicts with an existing definition")
    sites = {site["code"]: site for site in current["sites"]}
    for row in assignments:
        site = sites.get(row["site_code"])
        if not site:
            raise ValueError(f"Estate_Assignments row {row['_line']}: site must already exist")
        organisation = find("organisations", row["organisation_code"])
        unit = find("units", row["unit_code"], organisation) if row["unit_code"] else None
        if (site["organisation_id"], site["unit_id"]) == (organisation, unit):
            continue
        if site["organisation_id"] is not None:
            raise ValueError(f"Estate_Assignments row {row['_line']}: site is already assigned elsewhere")
        api.call("PUT", f"{prefix}/sites/{site['id']}", {"organisation_id": organisation, "unit_id": unit})
        site.update(organisation_id=organisation, unit_id=unit)


def main():
    parser = argparse.ArgumentParser(description="Safeguarded, opt-in SiteAtlas private demo workbook importer")
    parser.add_argument("--workbook", required=True, type=Path)
    parser.add_argument("--base-url", default="http://127.0.0.1:8082")
    parser.add_argument("--tenant-id")
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--dry-run", action="store_true")
    modes.add_argument("--apply", action="store_true")
    parser.add_argument("--confirm-disposable-tenant", action="store_true")
    args = parser.parse_args()
    private_endpoint(args.base_url)
    if not args.workbook.exists() or args.workbook.suffix.lower() != ".xlsx":
        parser.error("Choose an existing local .xlsx private workbook")
    try:
        from openpyxl import load_workbook
    except ImportError as exc:
        raise SystemExit("Install local dependency: python -m pip install openpyxl") from exc
    workbook = load_workbook(args.workbook, read_only=True, data_only=True)
    try:
        groups = read_workbook(workbook)
    finally:
        workbook.close()
    print("Validated enabled rows: " + ", ".join(f"{sheet}={len(rows)}" for sheet, rows in groups.items()))
    if not args.apply:
        print("DRY RUN ONLY: no API requests or writes. Enable selected IMPORT cells and rerun with --apply when ready.")
        return
    if not args.confirm_disposable_tenant:
        parser.error("--apply requires --confirm-disposable-tenant")
    if not any(groups.values()):
        parser.error("No explicitly enabled rows to import")
    if not args.tenant_id:
        parser.error("--tenant-id is required when applying")
    uuid.UUID(args.tenant_id)
    token = os.environ.get("OPERARY_DEMO_TOKEN", "").strip()
    if not token:
        parser.error("OPERARY_DEMO_TOKEN must contain a signed, scoped developer token")
    execute(API(args.base_url.rstrip("/"), token, args.tenant_id), groups)
    print("Private synthetic demo import complete. Never publish this workbook or its data.")

if __name__ == "__main__":
    try:
        main()
    except (ValueError, RuntimeError) as exc:
        print(f"Import stopped: {exc}", file=sys.stderr)
        sys.exit(2)
