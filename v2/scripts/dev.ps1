# Operary v2 local lifecycle for Windows PowerShell 5.1+ / PowerShell 7.
# Does not manage PostgreSQL, seed real data, or create production credentials.
param([ValidateSet("up","start","down","stop","restart","status","health","logs","test","migrate","migrate-check","help")][string]$Action="help")
$ErrorActionPreference="Stop"
$Root=(Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$Runtime=Join-Path $Root ".runtime"
$Web=Join-Path $Root "web"
$ApiPidFile=Join-Path $Runtime "api.pid"
$WebPidFile=Join-Path $Runtime "web.pid"
New-Item -ItemType Directory -Path $Runtime -Force | Out-Null

function Get-TrackedProcess([string]$PidFile) {
 if (!(Test-Path $PidFile)) { return $null }
 $raw=(Get-Content $PidFile -Raw).Trim()
 $id=0
 if (![int]::TryParse($raw,[ref]$id)) { return $null }
 return Get-Process -Id $id -ErrorAction SilentlyContinue
}
function Start-Local {
 if (!(Get-Command go -ErrorAction SilentlyContinue)) { throw "Go 1.23+ is required" }
 if (!(Get-Command npm -ErrorAction SilentlyContinue)) { throw "Node 22+ and npm are required" }
 if (!(Get-Command node -ErrorAction SilentlyContinue)) { throw "Node executable not found" }
 if (!(Test-Path (Join-Path $Web "node_modules"))) {
   Push-Location $Web
   try { & npm install; if ($LASTEXITCODE -ne 0) { throw "npm install failed" } }
   finally { Pop-Location }
 }
 if (!(Get-TrackedProcess $ApiPidFile)) {
   Push-Location $Root
   try {
     & go mod tidy
     if ($LASTEXITCODE -ne 0) { throw "Go module tidy failed" }
     $bin=Join-Path $Runtime "operary-api.exe"
     & go build -o $bin ./cmd/api
     if ($LASTEXITCODE -ne 0) { throw "Go API build failed" }
     $proc=Start-Process -FilePath $bin -WorkingDirectory $Root -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $Runtime "api.out.log") -RedirectStandardError (Join-Path $Runtime "api.err.log")
     Set-Content -Path $ApiPidFile -Value $proc.Id
   } finally { Pop-Location }
 }
 if (!(Get-TrackedProcess $WebPidFile)) {
   $proc=Start-Process -FilePath "node" -ArgumentList @("./node_modules/vite/bin/vite.js","--host","127.0.0.1","--port","5174") -WorkingDirectory $Web -PassThru -WindowStyle Hidden -RedirectStandardOutput (Join-Path $Runtime "web.out.log") -RedirectStandardError (Join-Path $Runtime "web.err.log")
   Set-Content -Path $WebPidFile -Value $proc.Id
 }
 Write-Host "Operary UI: http://127.0.0.1:5174  API: http://127.0.0.1:8082"
 Write-Host "Protected API routes require your test DATABASE_URL and OPERARY_OIDC_* settings."
}
function Stop-Local {
 foreach ($p in @($WebPidFile,$ApiPidFile)) {
   $proc=Get-TrackedProcess $p
   if ($proc) {
     Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
     for ($i=0; $i -lt 50; $i++) {
       if (!(Get-Process -Id $proc.Id -ErrorAction SilentlyContinue)) { break }
       Start-Sleep -Milliseconds 100
     }
     if (Get-Process -Id $proc.Id -ErrorAction SilentlyContinue) { throw "Process $($proc.Id) is still running" }
   }
   Remove-Item -Path $p -Force -ErrorAction SilentlyContinue
 }
 Write-Host "Tracked development processes stopped."
}
function Show-Status {
 foreach ($pair in @(@("API",$ApiPidFile),@("UI",$WebPidFile))) {
   $proc=Get-TrackedProcess $pair[1]
   if ($proc) { Write-Host "$($pair[0]): running (PID $($proc.Id))" }
   else { Write-Host "$($pair[0]): not running" }
 }
 foreach ($uri in @("http://127.0.0.1:8082/healthz","http://127.0.0.1:5174/")) {
   try { $null=Invoke-WebRequest -Uri $uri -TimeoutSec 2 -UseBasicParsing; Write-Host "reachable: $uri" }
   catch { Write-Host "not reachable: $uri" }
 }
}
switch ($Action) {
 {$_ -in @("up","start")} { Start-Local; break }
 {$_ -in @("down","stop")} { Stop-Local; break }
 "restart" { Stop-Local; Start-Local; break }
 {$_ -in @("status","health")} { Show-Status; break }
 "logs" {
   foreach ($name in @("api.out.log","api.err.log","web.out.log","web.err.log")) {
     $file=Join-Path $Runtime $name
     Write-Host "=== $name ==="
     if (Test-Path $file) { Get-Content $file -Tail 35 }
   }
   break
 }
 "test" {
   Push-Location $Root
   try { & go test ./...; if ($LASTEXITCODE -ne 0) { throw "Go tests failed" } }
   finally { Pop-Location }
   Push-Location $Web
   try {
     & npm test; if ($LASTEXITCODE -ne 0) { throw "Web tests failed" }
     & npm run build; if ($LASTEXITCODE -ne 0) { throw "Web build failed" }
   } finally { Pop-Location }
   break
 }
 "migrate" { Push-Location $Root; try { & python scripts/migrate.py; if ($LASTEXITCODE -ne 0) { throw "Migration failed" } } finally { Pop-Location }; break }
 "migrate-check" { Push-Location $Root; try { & python scripts/migrate.py --check; if ($LASTEXITCODE -ne 0) { throw "Migration check failed" } } finally { Pop-Location }; break }
 default { Write-Host "Usage: .\scripts\dev.ps1 [up|down|restart|status|logs|test|migrate|migrate-check]" }
}
