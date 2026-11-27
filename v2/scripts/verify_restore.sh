#!/usr/bin/env bash
# Safeguarded disposable PostgreSQL recovery rehearsal.
# NEVER runs on production, never overwrites an existing database.
set -euo pipefail
: "${OPERARY_RESTORE_TEST_ONLY:?Set OPERARY_RESTORE_TEST_ONLY=YES only in disposable CI}"
[[ "$OPERARY_RESTORE_TEST_ONLY" == "YES" ]] || { echo "Restore rehearsal not authorised" >&2; exit 2; }
: "${PGDATABASE:?Set a disposable source PostgreSQL database name}"
[[ "$PGDATABASE" =~ ^[a-z0-9_]+_ci$ ]] || { echo "Only databases ending _ci may be rehearsed" >&2; exit 2; }
for command in pg_dump pg_restore createdb dropdb psql; do
 command -v "$command" >/dev/null || { echo "Missing PostgreSQL client command: $command" >&2; exit 2; }
done
source_db="$PGDATABASE"
# Use a client of the same PostgreSQL major version as the disposable server.
server_num="$(psql -X -w -At -d "$source_db" -v ON_ERROR_STOP=1 -c 'SHOW server_version_num')"
server_major="$((server_num / 10000))"
client_major="$(pg_dump --version | awk '{split($3,parts,"."); print parts[1]}')"
if [[ "$server_major" != "$client_major" ]]; then
 echo "Refusing restore rehearsal with pg_dump major $client_major against server major $server_major" >&2
 exit 2
fi
clone_db="${source_db}_restore_test"
dump="$(mktemp)"
created=0
cleanup(){
 rm -f "$dump"
 if [[ $created -eq 1 ]]; then PGDATABASE="$source_db" dropdb --if-exists "$clone_db"; fi
}
trap cleanup EXIT
# Never drop or reuse a database that someone else created.
if psql -X -w -At -d postgres -v ON_ERROR_STOP=1 -c "SELECT 1 FROM pg_database WHERE datname='$clone_db'" | grep -q '^1$'; then
 echo "Refusing to overwrite pre-existing restore database $clone_db" >&2
 exit 2
fi
echo "Building sealed backup for disposable source $source_db"
pg_dump -w --format=custom --no-owner --no-acl --file="$dump" "$source_db"
createdb "$clone_db"
created=1
PGDATABASE="$clone_db" pg_restore -w --no-owner --no-acl --exit-on-error -d "$clone_db" "$dump"
source_migrations="$(psql -X -w -At -d "$source_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM platform.schema_migrations')"
clone_migrations="$(psql -X -w -At -d "$clone_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM platform.schema_migrations')"
source_cases="$(psql -X -w -At -d "$source_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM execution.resolution_cases')"
clone_cases="$(psql -X -w -At -d "$clone_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM execution.resolution_cases')"
source_history="$(psql -X -w -At -d "$source_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM execution.obligation_observations')"
clone_history="$(psql -X -w -At -d "$clone_db" -v ON_ERROR_STOP=1 -c 'SELECT count(*) FROM execution.obligation_observations')"
if [[ "$source_migrations" != "$clone_migrations" || "$source_cases" != "$clone_cases" || "$source_history" != "$clone_history" ]]; then
 echo "Restore rehearsal mismatch: schema ledger, cases or obligation history" >&2
 exit 1
fi
echo "Restore rehearsal passed: migrations=$clone_migrations cases=$clone_cases observation_history=$clone_history"
