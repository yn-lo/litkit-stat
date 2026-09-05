# gostats 全量门禁 — Windows PowerShell
#
# 用法：.harness/constraints/gate.ps1
# 一步跑完：gofmt → build → lint → vet → test+cover → govulncheck → arch-check → oracle-check → passthrough-check。
#
# 退出码：
#   0 — 全部通过
#   1 — 任一门禁失败

$ErrorActionPreference = "Stop"

Write-Host "[1/9] gofmt" -ForegroundColor Cyan
$unformatted = gofmt -l .
if ($unformatted) { Write-Host "FAIL: gofmt`n$unformatted" -ForegroundColor Red; exit 1 }

Write-Host "[2/9] go build" -ForegroundColor Cyan
go build ./...
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: go build" -ForegroundColor Red; exit 1 }

Write-Host "[3/9] golangci-lint" -ForegroundColor Cyan
golangci-lint run ./... --config "$PSScriptRoot/style/.golangci.yml"
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: golangci-lint" -ForegroundColor Red; exit 1 }

Write-Host "[4/9] go vet" -ForegroundColor Cyan
go vet ./...
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: go vet" -ForegroundColor Red; exit 1 }

Write-Host "[5/9] go test + coverage" -ForegroundColor Cyan
go test ./... "-coverprofile=coverage.out"
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: go test" -ForegroundColor Red; exit 1 }
$covOut = go tool cover "-func=coverage.out"
$covLine = ($covOut | Select-String "^total:").ToString()
$pct = [float]([regex]::Match($covLine, '([0-9.]+)%').Groups[1].Value)
if ($pct -lt 60) { Write-Host "FAIL: coverage $pct% < 60%" -ForegroundColor Red; exit 1 }
Remove-Item coverage.out -ErrorAction SilentlyContinue

Write-Host "[6/9] govulncheck" -ForegroundColor Cyan
govulncheck ./...
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: govulncheck" -ForegroundColor Red; exit 1 }

Write-Host "[7/9] arch-check" -ForegroundColor Cyan
go run .harness/constraints/arch/main.go
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: arch-check" -ForegroundColor Red; exit 1 }

Write-Host "[8/9] oracle-check (R 对拍)" -ForegroundColor Cyan
$hasR = Get-Command Rscript -ErrorAction SilentlyContinue
if (-not $hasR) {
    Write-Host "SKIP: 未检测到 Rscript，跳过 oracle 对拍（优雅降级）。CI 服务器应装 R 跑全量。" -ForegroundColor Yellow
} else {
    # 有 R 时：跑 ORACLE 下 R 脚本生成答案，并跑 Go 对拍测试
    go test ./... -run Oracle
    if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: oracle-check" -ForegroundColor Red; exit 1 }
}

Write-Host "[9/9] passthrough-check (统计变量透传契约)" -ForegroundColor Cyan
go test ./stats -run TestPassthroughContract
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: passthrough-check" -ForegroundColor Red; exit 1 }

Write-Host "===== ALL GATES PASSED =====" -ForegroundColor Green