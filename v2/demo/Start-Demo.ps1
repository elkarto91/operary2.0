[CmdletBinding(DefaultParameterSetName = 'Start')]
param(
    [Parameter(Mandatory, Position = 0, ParameterSetName = 'Start')]
    [string]$DemoPath,

    [Parameter(Mandatory, ParameterSetName = 'Stop')]
    [switch]$Stop
)
$ErrorActionPreference = 'Stop'
$installRoots = @(
    (Join-Path $env:ProgramFiles 'Docker\Docker')
    (Join-Path $env:LOCALAPPDATA 'Programs\DockerDesktop')
)
$dockerCommand = Get-Command docker.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
$docker = $dockerCommand.Source
if (-not $docker) {
    $docker = $installRoots | ForEach-Object { Join-Path $_ 'resources\bin\docker.exe' } |
        Where-Object { Test-Path -LiteralPath $_ -PathType Leaf } | Select-Object -First 1
}
if (-not $docker) {
    throw 'Docker CLI was not found. Install Docker Desktop from https://docs.docker.com/desktop/setup/install/windows-install/, open it once, and rerun this command.'
}

$context = & $docker context show
if ($LASTEXITCODE -ne 0) { throw 'Could not read the active Docker context.' }
$endpoint = & $docker context inspect $context --format '{{.Endpoints.docker.Host}}'
if ($env:DOCKER_HOST -and -not $env:DOCKER_CONTEXT) { $endpoint = $env:DOCKER_HOST }
if ($LASTEXITCODE -ne 0 -or $endpoint -notmatch '^npipe:////\./pipe/(docker_engine|dockerDesktopLinuxEngine)$') {
    throw 'Select a local Docker Desktop Linux context before opening the private demo.'
}

function Get-LocalDockerEngine {
    $ErrorActionPreference = 'SilentlyContinue'
    $version = & $docker version --format '{{.Server.Os}} {{.Server.Version}}' 2>$null
    if ($LASTEXITCODE -eq 0) { return $version }
}

$engine = Get-LocalDockerEngine
if (-not $engine -and -not $Stop) {
    $desktop = $installRoots | ForEach-Object { Join-Path $_ 'Docker Desktop.exe' } |
        Where-Object { Test-Path -LiteralPath $_ -PathType Leaf } | Select-Object -First 1
    if ($desktop) {
        if (-not (Get-Process -Name 'Docker Desktop' -ErrorAction SilentlyContinue)) {
            Start-Process -FilePath $desktop
        }
        Write-Host 'Waiting for the Docker Desktop engine...'
        $deadline = (Get-Date).AddSeconds(90)
        do {
            Start-Sleep -Seconds 2
            $engine = Get-LocalDockerEngine
        } until ($engine -or (Get-Date) -ge $deadline)
    }
}
if (-not $engine) {
    throw 'Docker Desktop is installed but the engine is unavailable. Open Docker Desktop, finish any first-run prompts, and rerun the launcher when the engine is running.'
}
if ($engine -notmatch '^linux (\d+)\.' -or [int]$Matches[1] -lt 28) {
    throw 'Switch Docker Desktop to Linux containers and use Docker Engine 28 or later.'
}
& $docker compose version | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Docker Compose v2 is required.' }

$statePath = Join-Path $env:LOCALAPPDATA 'Operary\DockerDemo'
$envFile = Join-Path $statePath 'compose.env'
$composeArgs = @('--file', (Join-Path $PSScriptRoot 'compose.yml'), '--env-file', $envFile)

function New-LocalPassword {
    $bytes = New-Object byte[] 32
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    try { $rng.GetBytes($bytes) }
    finally { $rng.Dispose() }
    return [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant()
}

if ($Stop) {
    if (-not (Test-Path -LiteralPath $envFile -PathType Leaf)) { return }
    & $docker compose @composeArgs stop
    if ($LASTEXITCODE -ne 0) { throw 'Could not stop the private demo.' }
    return
}

$inputFile = Get-Item -LiteralPath $DemoPath
if ($inputFile.PSIsContainer) { $inputFile = Get-Item -LiteralPath (Join-Path $inputFile.FullName 'Operary_Private_Demo.xlsx') }
$kind = $inputFile.Extension.ToLowerInvariant()
if ($inputFile.PSIsContainer -or $kind -notin '.xlsx', '.zip') {
    throw 'Supply the private demo ZIP, the workbook, or the extracted kit folder.'
}

$parent = $inputFile.Directory
while ($null -ne $parent) {
    if (Test-Path -LiteralPath (Join-Path $parent.FullName '.git')) {
        throw 'Move the workbook or kit ZIP outside your Git checkout before starting the demo.'
    }
    $parent = $parent.Parent
}

New-Item -ItemType Directory -Path $statePath -Force | Out-Null
if (-not (Test-Path -LiteralPath $envFile -PathType Leaf)) {
    $passwords = @(
        "OPERARY_DEMO_DB_ADMIN_PASSWORD=$(New-LocalPassword)"
        "OPERARY_DEMO_DB_RUNTIME_PASSWORD=$(New-LocalPassword)"
    )
    [System.IO.File]::WriteAllLines($envFile, [string[]]$passwords, [System.Text.Encoding]::ASCII)
}

$oldInput = $env:OPERARY_DEMO_INPUT
$oldKind = $env:OPERARY_DEMO_INPUT_KIND
$env:OPERARY_DEMO_INPUT = $inputFile.FullName.Replace('\', '/')
$env:OPERARY_DEMO_INPUT_KIND = $kind.TrimStart('.')
try {
    & $docker compose @composeArgs up -d --wait --wait-timeout 90 db
    if ($LASTEXITCODE -ne 0) { throw 'The private demo database did not start.' }
    & $docker compose @composeArgs up -d --wait --wait-timeout 190 --build --force-recreate --no-deps app
    if ($LASTEXITCODE -ne 0) {
        & $docker compose @composeArgs logs --tail 35 app
        throw 'The private demo did not start. See the app logs above.'
    }
    $launch = & $docker compose @composeArgs exec -T app cat /run/operary-launch-url
    if ($LASTEXITCODE -ne 0 -or $launch -notmatch '^http://127\.0\.0\.1:5175/#local-demo=[a-zA-Z0-9_.-]+$') {
        throw 'Could not open the local demo session.'
    }
    Start-Process $launch
    Write-Host 'Opened the private demo on http://127.0.0.1:5175. Open Estate for an estate workbook or Sites & capabilities for a site-only workbook.'
}
finally {
    $env:OPERARY_DEMO_INPUT = $oldInput
    $env:OPERARY_DEMO_INPUT_KIND = $oldKind
}
