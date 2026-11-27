#!/usr/bin/env bash
# Local development lifecycle. Never runs database migrations without an explicit command.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUNTIME="$ROOT/.runtime"
API_PID="$RUNTIME/api.pid"
WEB_PID="$RUNTIME/web.pid"
mkdir -p "$RUNTIME"
alive(){ [[ -f "$1" ]] && kill -0 "$(cat "$1")" 2>/dev/null; }
start(){
 command -v go >/dev/null || { echo "Go is required" >&2; exit 1; }
 command -v npm >/dev/null || { echo "Node.js/npm is required" >&2; exit 1; }
 if [[ ! -d "$ROOT/web/node_modules" ]]; then (cd "$ROOT/web" && npm install); fi
 if ! alive "$API_PID"; then
   (cd "$ROOT" && go mod tidy && go build -o "$RUNTIME/operary-api" ./cmd/api)
   (cd "$ROOT"; nohup "$RUNTIME/operary-api" >"$RUNTIME/api.log" 2>&1 & echo $! > "$API_PID")
 fi
 if ! alive "$WEB_PID"; then
   (cd "$ROOT/web"; nohup node ./node_modules/vite/bin/vite.js --host 127.0.0.1 --port 5174 >"$RUNTIME/web.log" 2>&1 & echo $! > "$WEB_PID")
 fi
 echo "Local app launched: API http://127.0.0.1:8082 ; web http://127.0.0.1:5174"
 echo "Run ./scripts/dev.sh status to inspect health and logs."
 echo "Note: authenticated APIs require DATABASE_URL and all OPERARY_OIDC_* variables."
}
stop(){
 for f in "$WEB_PID" "$API_PID"; do
   if alive "$f"; then
     pid="$(cat "$f")"
     # This PID tracks the directly launched API binary or Vite node process.
     kill "$pid" 2>/dev/null || true
     for ((attempt=0; attempt<50; attempt++)); do
       if ! kill -0 "$pid" 2>/dev/null; then break; fi
       sleep 0.1
     done
     if kill -0 "$pid" 2>/dev/null; then
       echo "Tracked process $pid did not stop cleanly; inspect before restarting." >&2
       return 1
     fi
   fi
   rm -f "$f"
 done
 echo "Stopped tracked local development processes."
}
status(){
 for name in api web; do
   f="$RUNTIME/$name.pid"
   if alive "$f"; then echo "$name: running (pid $(cat "$f"))"; else echo "$name: not running"; fi
 done
 for endpoint in http://127.0.0.1:8082/healthz http://127.0.0.1:5174; do
   if curl --fail --silent --show-error --max-time 2 --output /dev/null "$endpoint"; then echo "reachable: $endpoint"; else echo "not reachable: $endpoint"; fi
 done
}
case "${1:-help}" in
 up|start) start ;;
 down|stop) stop ;;
 restart) stop; start ;;
 status|health) status ;;
 logs) echo "=== API ==="; tail -n 35 "$RUNTIME/api.log" 2>/dev/null || true; echo "=== WEB ==="; tail -n 35 "$RUNTIME/web.log" 2>/dev/null || true ;;
 test) (cd "$ROOT" && go test ./...); (cd "$ROOT/web" && npm test && npm run build) ;;
 migrate) (cd "$ROOT" && python3 scripts/migrate.py) ;;
 migrate-check) (cd "$ROOT" && python3 scripts/migrate.py --check) ;;
 *) echo "Usage: ./scripts/dev.sh {up|down|restart|status|logs|test|migrate|migrate-check}" ;;
esac
