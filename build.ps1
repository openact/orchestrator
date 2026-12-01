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
$ldflags = "-s -w -X main.version=$version"

# GUI 版：无控制台窗口，双击直接打开网页界面（web UI）
go build -ldflags "$ldflags -H windowsgui" -o orchestrator.exe ./cmd/orchestrator
# CLI 版：有控制台窗口，用于 -headless 跑批 / 脚本 / CI
go build -ldflags $ldflags -o orchestrator-cli.exe ./cmd/orchestrator

Pop-Location
Write-Host "Done: orchestrator.exe (GUI) + orchestrator-cli.exe (CLI)" -ForegroundColor Green
