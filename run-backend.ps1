param(
  [switch]$Stop
)

$root = $PSScriptRoot
$pidFile = Join-Path $root "logs\.pids"
New-Item -ItemType Directory -Path (Join-Path $root "logs") -Force | Out-Null

function Start-GoService {
  param($Name, $Port)

  $dir = Join-Path $root $Name
  $binDir = Join-Path $dir "bin"
  New-Item -ItemType Directory -Path $binDir -Force | Out-Null
  $binary = Join-Path $binDir "$Name.exe"
  $logFile = Join-Path $root "logs\$Name.log"
  $errFile = Join-Path $root "logs\$Name.err"

  # Compila se o binario nao existir
  if (-not (Test-Path $binary)) {
    Write-Host "  Compilando $Name..." -ForegroundColor DarkGray
    $build = Start-Process -FilePath "go" -ArgumentList "build -o `"$binary`" ." -WorkingDirectory $dir -Wait -PassThru -NoNewWindow
    if ($build.ExitCode -ne 0) {
      Write-Host "  ERRO compilando $Name" -ForegroundColor Red
      return $null
    }
  }

  # Prepara ambiente
  $env:PORT = $Port.ToString()
  $env:EVENT_SERVICE_URL = "http://localhost:8084"
  $env:CATALOG_URL = "http://localhost:8081"
  $env:STREAM_URL = "http://localhost:8082"
  $env:RECOMMENDATION_URL = "http://localhost:8083"
  $env:MONITORING_URL = "http://localhost:8085"
  $env:RECOVERY_URL = "http://localhost:8086"
  $env:GATEWAY_URL = "http://localhost:8080"
  $env:CHECK_INTERVAL = "5"
  $env:RECOVERY_DELAY = "3"

  # Roda o binario compilado
  $proc = Start-Process -FilePath $binary `
    -WorkingDirectory $dir `
    -RedirectStandardOutput $logFile `
    -RedirectStandardError $errFile `
    -WindowStyle Hidden `
    -PassThru

  Write-Host "  [$Port] $Name -> PID $($proc.Id)" -ForegroundColor Green
  return $proc
}

if ($Stop) {
  Write-Host "Parando servicos..." -ForegroundColor Yellow
  if (Test-Path $pidFile) {
    Get-Content $pidFile | ForEach-Object {
      $parts = $_ -split ','
      $name = $parts[0]
      $processId = [int]$parts[1]
      # Tambem mata processos filhos pelo nome
      try {
        Stop-Process -Id $processId -Force -ErrorAction Stop
        Write-Host "  $name (PID $processId) parado" -ForegroundColor Green
      } catch {
        Write-Host "  $name (PID $processId) ja finalizado" -ForegroundColor Yellow
      }
    }
    # Mata qualquer binario compilado que tenha sobrado
    Get-ChildItem -Path $root -Recurse -Filter "*.exe" -Depth 2 | ForEach-Object {
      $procName = $_.Name.Replace('.exe', '')
      Get-Process -Name $procName -ErrorAction SilentlyContinue | ForEach-Object {
        Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
      }
    }
    Remove-Item $pidFile -Force
  }
  Write-Host "Todos os servicos parados." -ForegroundColor Green
  return
}

if (Test-Path $pidFile) {
  Write-Host "Servicos ja parecem estar rodando. Execute primeiro:" -ForegroundColor Yellow
  Write-Host "  .\run-backend.ps1 -Stop" -ForegroundColor Red
  exit 1
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  StreamOps - Iniciando servicos..." -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$services = @(
  @{Name="event-service"; Port=8084},
  @{Name="catalog-service"; Port=8081},
  @{Name="stream-service"; Port=8082},
  @{Name="recommendation-service"; Port=8083},
  @{Name="monitoring-service"; Port=8085},
  @{Name="recovery-service"; Port=8086},
  @{Name="api-gateway"; Port=8080}
)

# Compila todos primeiro (em paralelo)
Write-Host "Compilando servicos..." -ForegroundColor Cyan
foreach ($svc in $services) {
  $dir = Join-Path $root $svc.Name
  $binDir = Join-Path $dir "bin"
  New-Item -ItemType Directory -Path $binDir -Force | Out-Null
  $binary = Join-Path $binDir "$($svc.Name).exe"
  if (-not (Test-Path $binary)) {
    Write-Host "  go build $($svc.Name)..." -ForegroundColor DarkGray
    Start-Process -FilePath "go" -ArgumentList "build -o `"$binary`" ." -WorkingDirectory $dir -Wait -NoNewWindow
  }
}
Write-Host ""

# Inicia todos
$pids = @()
foreach ($svc in $services) {
  $proc = Start-GoService -Name $svc.Name -Port $svc.Port
  if ($proc) {
    $pids += "$($svc.Name),$($proc.Id)"
  }
  Start-Sleep -Milliseconds 300
}

Start-Sleep -Seconds 5

$pids | Out-File -FilePath $pidFile -Encoding utf8

Write-Host ""
Write-Host "Verificando servicos..." -ForegroundColor Cyan

$allOk = $true
foreach ($svc in $services) {
  $port = $svc.Port
  try {
    $resp = Invoke-WebRequest -Uri "http://localhost:$port/health" -TimeoutSec 3 -UseBasicParsing
    $data = $resp.Content | ConvertFrom-Json
    Write-Host "  $($svc.Name) -> $($data.status) ($port)" -ForegroundColor Green
  } catch {
    Write-Host "  $($svc.Name) -> INICIANDO ($port)" -ForegroundColor Yellow
    Write-Host "    Log: .\logs\$($svc.Name).log" -ForegroundColor Gray
    $allOk = $false
  }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  StreamOps rodando!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Frontend: npm run dev (na pasta frontend/)" -ForegroundColor White
Write-Host "  Gateway:  http://localhost:8080" -ForegroundColor White
Write-Host "  Logs:     .\logs\" -ForegroundColor White
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Comandos uteis:" -ForegroundColor Yellow
Write-Host "  .\run-backend.ps1 -Stop     -> parar todos" -ForegroundColor Gray
Write-Host "  Get-Process -Name *-service* -> listar servicos rodando" -ForegroundColor Gray
Write-Host "  Get-Content .\logs\*.log    -> ver logs" -ForegroundColor Gray
Write-Host ""
