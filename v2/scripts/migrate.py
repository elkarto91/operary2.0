#!/usr/bin/env python3
"""Operary v2 PostgreSQL migration runner.

Run with PGHOST/PGPORT/PGDATABASE/PGUSER/PGPASSWORD (or PG* libpq settings).
Requires psql; never passes passwords on argv. Every migration and ledger record
are committed in the SAME transaction under a PostgreSQL advisory lock.

The migration owner is a different principal from the application runtime role.
"""
from __future__ import annotations

import argparse
import hashlib
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

MIGRATIONS = Path(__file__).resolve().parent.parent / "db" / "migrations"
MIGRATION_NAME = re.compile(r"^([0-9]{4})_[a-z0-9_]+\.sql$")
LOCK_KEY = 2026112702  # A stable process-wide, database-scoped advisory lock


def psql(sql_file: Path | None = None, *, query: str | None = None) -> str:
    cmd = ["psql", "-X", "-w", "-v", "ON_ERROR_STOP=1", "-A", "-t", "-q"]
    if sql_file is not None:
        cmd += ["-f", str(sql_file)]
    elif query is not None:
        cmd += ["-c", query]
    else:
        raise ValueError("sql_file or query required")
    result = subprocess.run(cmd, capture_output=True, text=True, check=False)
    if result.returncode != 0:
        # Do not echo connection variables, application secrets, or SQL payloads.
        raise RuntimeError("PostgreSQL migration operation failed; consult protected CI/database logs")
    return result.stdout.strip()


def migrations() -> list[tuple[int, Path, str]]:
    found: list[tuple[int, Path, str]] = []
    for file in sorted(MIGRATIONS.glob("*.sql")):
        match = MIGRATION_NAME.fullmatch(file.name)
        if not match:
            raise ValueError(f"Invalid migration filename: {file.name}")
        version = int(match.group(1))
        if found and version != found[-1][0] + 1:
            raise ValueError(f"Non-contiguous migration versions: {file.name}")
        if not found and version != 1:
            raise ValueError("First migration must be numbered 0001")
        digest = hashlib.sha256(file.read_bytes()).hexdigest()
        found.append((version, file, digest))
    if not found:
        raise ValueError("No migrations found")
    return found


def quote_literal(s: str) -> str:
    return "'" + s.replace("'", "''") + "'"


def ensure_ledger() -> None:
    psql(query="""
        BEGIN;
        SELECT pg_advisory_xact_lock(2026112702);
        CREATE SCHEMA IF NOT EXISTS platform;
        CREATE TABLE IF NOT EXISTS platform.schema_migrations (
            version integer PRIMARY KEY,
            filename text NOT NULL UNIQUE,
            checksum_sha256 char(64) NOT NULL,
            applied_at timestamptz NOT NULL DEFAULT now()
        );
        COMMIT;
    """)


def applied() -> dict[int, tuple[str, str]]:
    rows = psql(query="SELECT version || '|' || filename || '|' || checksum_sha256 FROM platform.schema_migrations ORDER BY version")
    result: dict[int, tuple[str, str]] = {}
    for line in rows.splitlines():
        if not line:
            continue
        version, filename, checksum = line.split("|", 2)
        result[int(version)] = (filename, checksum.strip())
    return result


def apply_one(version: int, file: Path, digest: str) -> None:
    # Guard against a concurrent runner between initial check and advisory lock.
    guard = (f"DO $migration_guard$ BEGIN "
             f"IF EXISTS (SELECT 1 FROM platform.schema_migrations WHERE version = {version}) "
             f"THEN RAISE EXCEPTION 'Migration already applied by concurrent runner'; END IF; "
             f"END $migration_guard$;")
    sql = ("BEGIN;\n"
           f"SELECT pg_advisory_xact_lock({LOCK_KEY});\n"
           + guard + "\n"
           + file.read_text(encoding="utf-8") + "\n"
           + "INSERT INTO platform.schema_migrations(version,filename,checksum_sha256) VALUES "
           + f"({version},{quote_literal(file.name)},{quote_literal(digest)});\n"
           + "COMMIT;\n")
    temp_name = None
    try:
        with tempfile.NamedTemporaryFile("w", encoding="utf-8", suffix=".sql", delete=False) as handle:
            temp_name = handle.name
            os.chmod(temp_name, 0o600)
            handle.write(sql)
        psql(Path(temp_name))
    finally:
        if temp_name:
            Path(temp_name).unlink(missing_ok=True)


def main() -> int:
    parser = argparse.ArgumentParser(description="Apply vetted Operary v2 SQL migrations")
    parser.add_argument("--check", action="store_true", help="validate numbered files/checksums without DB access")
    args = parser.parse_args()
    planned = migrations()
    if args.check:
        for version, file, checksum in planned:
            print(f"{version:04d} {file.name} {checksum}")
        return 0
    ensure_ledger()
    current = applied()
    local_versions = {v for v, _, _ in planned}
    if any(v not in local_versions for v in current):
        raise ValueError("Database has migrations missing from this checkout")
    for version, file, digest in planned:
        prior = current.get(version)
        if prior is not None:
            if prior != (file.name, digest):
                raise ValueError(f"Migration checksum/name drift at version {version:04d}")
            print(f"SKIP  {file.name} (verified)")
            continue
        apply_one(version, file, digest)
        print(f"APPLY {file.name}")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (RuntimeError, ValueError) as exc:
        print(f"Migration error: {exc}", file=sys.stderr)
        sys.exit(1)
