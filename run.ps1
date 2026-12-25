param(
    [Parameter(Position = 0)]
    [ValidateSet("dev", "start", "build", "migrate", "help")]
    [string]$Command = "help"
)

$BinaryPath = "bin\veltris-service.exe"

switch ($Command) {
    "migrate" {
        Write-Host "Running database migration..." -ForegroundColor Cyan
        go run . migrate
    }
    "dev" {
        Write-Host "Starting development server..." -ForegroundColor Green
        $env:APP_ENV = "development"
        go run .
    }
    "build" {
        Write-Host "Building binary to $BinaryPath..." -ForegroundColor Cyan
        New-Item -ItemType Directory -Force -Path "bin" | Out-Null
        go build -o $BinaryPath .
        if ($LASTEXITCODE -eq 0) {
            Write-Host "Build succeeded: $BinaryPath" -ForegroundColor Green
        }
    }
    "start" {
        if (-not (Test-Path $BinaryPath)) {
            Write-Host "Binary not found, building first..." -ForegroundColor Yellow
            New-Item -ItemType Directory -Force -Path "bin" | Out-Null
            go build -o $BinaryPath .
            if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
        }
        Write-Host "Starting production server..." -ForegroundColor Green
        $env:APP_ENV = "production"
        & $BinaryPath
    }
    default {
        Write-Host "Available commands:" -ForegroundColor Cyan
        Write-Host "  .\run.ps1 dev      - Run server in development mode"
        Write-Host "  .\run.ps1 start    - Build (if needed) & run server in production mode"
        Write-Host "  .\run.ps1 build    - Build binary to bin\veltris-service.exe"
        Write-Host "  .\run.ps1 migrate  - Run database migrations"
    }
}
