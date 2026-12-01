# build.ps1 — build orchestrator (frontend + backend)
$ErrorActionPreference = "Stop"
$dir = $PSScriptRoot
Push-Location $dir

Write-Host "=== Building frontend (Vue3 + Vite) ===" -ForegroundColor Cyan
Push-Location frontend
npm install
npm run build
Pop-Location

Write-Host "=== Building backend (Go) ===" -ForegroundColor Cyan
$version = (Get-Date -Format "yyyyMMdd")
go build -ldflags "-s -w -X main.version=$version" -o orchestrator.exe ./cmd/orchestrator

Pop-Location
Write-Host "Done: orchestrator.exe" -ForegroundColor Green
