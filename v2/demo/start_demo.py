"""Start the isolated local stack and load the selected private workbook."""
import io
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import time
from urllib.error import URLError
from urllib.request import urlopen
from zipfile import BadZipFile, ZipFile

import jwt
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric import rsa
from openpyxl import load_workbook

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))
from import_demo_workbook import API, execute, read_workbook

ORIGIN = "http://127.0.0.1:8082"
TENANT = "a4247cf3-9286-4df2-9424-703546a91f69"
ACTOR = "6dd676ee-46b3-43fd-aba4-58f51c440c2b"
ISSUER = "https://operary-docker-demo.invalid/"
AUDIENCE = "operary-v2"
SUBJECT = "local-demo-admin"
WORKBOOK_LIMIT = 32 * 1024 * 1024
SESSION = Path("/run/operary-launch-url")

PROVISION = f"""
\\getenv runtime_password OPERARY_DEMO_DB_RUNTIME_PASSWORD
BEGIN;
SELECT 'CREATE ROLE operary_demo_runtime LOGIN INHERIT NOSUPERUSER NOBYPASSRLS'
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'operary_demo_runtime') \\gexec
ALTER ROLE operary_demo_runtime PASSWORD :'runtime_password';
GRANT operary_app TO operary_demo_runtime;
INSERT INTO platform.tenants(id,slug,name)
VALUES ('{TENANT}','private-demo','Private Operary Demo') ON CONFLICT DO NOTHING;
INSERT INTO platform.actors(tenant_id,id,issuer,external_subject,display_name)
VALUES ('{TENANT}','{ACTOR}','{ISSUER}','{SUBJECT}','Local Demo Administrator') ON CONFLICT DO NOTHING;
INSERT INTO platform.memberships(tenant_id,actor_id,role_code)
VALUES ('{TENANT}','{ACTOR}','tenant_admin') ON CONFLICT DO NOTHING;
COMMIT;
"""


def workbook_rows(path, kind):
    if kind == "zip":
        with ZipFile(path) as kit:
            workbook = kit.getinfo("Operary_Private_Demo.xlsx")
            if workbook.file_size > WORKBOOK_LIMIT:
                raise ValueError("Workbook in demo ZIP exceeds 32 MB")
            data = kit.read(workbook)
    else:
        if path.stat().st_size > WORKBOOK_LIMIT:
            raise ValueError("Demo workbook exceeds 32 MB")
        data = path.read_bytes()
    with io.BytesIO(data) as source:
        book = load_workbook(source, read_only=True, data_only=True)
        try:
            groups = read_workbook(book, enable_all_if_none=True)
            if not any(groups.values()):
                raise ValueError("The private workbook has no demo records")
            return groups
        finally:
            book.close()


def wait_for_api(process):
    deadline = time.monotonic() + 45
    while time.monotonic() < deadline and process.poll() is None:
        try:
            with urlopen(ORIGIN + "/readyz", timeout=2) as response:
                if response.status == 200:
                    return
        except (URLError, TimeoutError):
            time.sleep(0.5)
    raise RuntimeError("The API did not become ready")


def main():
    groups = workbook_rows(Path("/input/demo"), os.environ["OPERARY_DEMO_INPUT_KIND"])
    admin = os.environ["OPERARY_DEMO_DB_ADMIN_PASSWORD"]
    runtime = os.environ["OPERARY_DEMO_DB_RUNTIME_PASSWORD"]
    if not all(re.fullmatch(r"[a-f0-9]{64}", password) for password in (admin, runtime)):
        raise ValueError("Use the launcher to create local database credentials")
    database_env = {
        **os.environ, "PGHOST": "db", "PGPORT": "5432", "PGDATABASE": "operary_private_demo",
        "PGUSER": "postgres", "PGPASSWORD": admin,
    }
    print("Applying database migrations.", flush=True)
    subprocess.run([sys.executable, "scripts/migrate.py"], check=True, env=database_env)
    subprocess.run(
        ["psql", "-X", "-q", "-w", "-v", "ON_ERROR_STOP=1"],
        input=PROVISION, check=True, text=True, env=database_env,
    )

    key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
    public_key = key.public_key().public_bytes(
        serialization.Encoding.PEM, serialization.PublicFormat.SubjectPublicKeyInfo,
    ).decode("ascii")
    now = int(time.time())
    token = jwt.encode(
        {"iss": ISSUER, "aud": AUDIENCE, "sub": SUBJECT, "iat": now, "exp": now + 86400},
        key, algorithm="RS256",
    )
    api_env = {
        "PATH": os.environ["PATH"],
        "DATABASE_URL": f"postgresql://operary_demo_runtime:{runtime}@db:5432/operary_private_demo?sslmode=disable",
        "OPERARY_OIDC_PUBLIC_KEY_PEM": public_key,
        "OPERARY_OIDC_ISSUER": ISSUER,
        "OPERARY_OIDC_AUDIENCE": AUDIENCE,
    }
    children = []

    def stop(signum, _frame):
        raise SystemExit(128 + signum)

    signal.signal(signal.SIGTERM, stop)
    signal.signal(signal.SIGINT, stop)
    try:
        api_process = subprocess.Popen(["/usr/local/bin/operary-api"], env=api_env)
        children.append(api_process)
        wait_for_api(api_process)
        api = API(ORIGIN, token, TENANT)
        api.call("POST", "/api/v2/siteatlas/industry-templates/fmcg/bootstrap", {})
        execute(api, groups)
        sizes = ", ".join(f"{len(rows)} {sheet}" for sheet, rows in groups.items())
        print(f"Private demo workbook loaded ({sizes}).", flush=True)
        fd = os.open(SESSION, os.O_CREAT | os.O_TRUNC | os.O_WRONLY, 0o600)
        with os.fdopen(fd, "w") as handle:
            handle.write(f"http://127.0.0.1:5175/#local-demo={TENANT}.{token}\n")
        children.append(subprocess.Popen(["nginx", "-g", "daemon off;"]))
        while all(process.poll() is None for process in children):
            time.sleep(0.5)
        raise RuntimeError("The API or web server stopped unexpectedly")
    finally:
        SESSION.unlink(missing_ok=True)
        for process in reversed(children):
            if process.poll() is None:
                process.terminate()
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    process.kill()
                    process.wait()


if __name__ == "__main__":
    try:
        main()
    except (BadZipFile, KeyError, OSError, RuntimeError, ValueError, subprocess.CalledProcessError) as error:
        sys.exit(f"Private demo could not start: {error}")
