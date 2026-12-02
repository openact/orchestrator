# build.ps1 — build orchestrator (frontend + backend)
$ErrorActionPreference = "Stop"
$dir = $PSScriptRoot

# ── 主题（改这里切换，再重新编译）：catppuccin-latte（默认）| rose-pine-dawn ──
$Theme = "catppuccin-latte"

function Assert-BuildTargetsAvailable {
    foreach ($name in @("orchestrator.exe", "orchestrator-cli.exe", "orchestrator.exe~", "orchestrator-cli.exe~")) {
        $target = Join-Path $dir $name
        if (Test-Path -LiteralPath $target) {
            try {
                $file = [System.IO.File]::Open($target, [System.IO.FileMode]::Open,
                    [System.IO.FileAccess]::ReadWrite,
                    ([System.IO.FileShare]::ReadWrite -bor [System.IO.FileShare]::Delete))
                $file.Dispose()
            }
            catch [System.IO.IOException], [System.UnauthorizedAccessException] {
                throw "Cannot build: '$target' is in use or not writable. Exit Orchestrator (stop tasks first), then retry. $($_.Exception.Message)"
            }
        }
    }
}

Assert-BuildTargetsAvailable
Push-Location $dir
try {
    Write-Host "=== Building frontend (Vue3 + Vite) ===" -ForegroundColor Cyan
    Push-Location frontend
    try {
        # 应用主题：把选中的主题拷贝成 theme.css（style.css 通过 @import 引用它）
        $themeSrc = Join-Path "src" "themes" "$Theme.css"
        $themeDst = Join-Path "src" "theme.css"
        if (-not (Test-Path -LiteralPath $themeSrc)) { throw "Unknown theme '$Theme' (expect: catppuccin-latte | rose-pine-dawn)" }
        Copy-Item -LiteralPath $themeSrc -Destination $themeDst -Force
        Write-Host "  Theme: $Theme" -ForegroundColor Cyan

        npm install
        if ($LASTEXITCODE -ne 0) { throw "npm install failed ($LASTEXITCODE)" }
        npm run build
        if ($LASTEXITCODE -ne 0) { throw "Frontend build failed ($LASTEXITCODE)" }
    }
    finally {
        Pop-Location
    }

    Assert-BuildTargetsAvailable
    Write-Host "=== Building backend (Go) ===" -ForegroundColor Cyan
    $version = (Get-Date -Format "yyyyMMdd")
    $ldflags = "-s -w -X main.version=$version"

    # GUI 版：无控制台窗口，双击直接打开网页界面（web UI）
    go build -ldflags "$ldflags -H windowsgui" -o orchestrator.exe ./cmd/orchestrator
    if ($LASTEXITCODE -ne 0) { throw "GUI build failed ($LASTEXITCODE)" }
    # CLI 版：有控制台窗口，用于 -headless 跑批 / 脚本 / CI
    go build -ldflags $ldflags -o orchestrator-cli.exe ./cmd/orchestrator
    if ($LASTEXITCODE -ne 0) { throw "CLI build failed ($LASTEXITCODE)" }

    Write-Host "Done: orchestrator.exe (GUI) + orchestrator-cli.exe (CLI)" -ForegroundColor Green
}
finally {
    Pop-Location
}
