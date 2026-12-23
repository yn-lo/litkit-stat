# gostats 全量门禁 — Windows PowerShell
#
# 用法：.harness/constraints/gate.ps1
# 一步跑完：gofmt → build → lint → vet → test+cover → govulncheck → arch-check → oracle-check → passthrough-check。
#
# 退出码：
#   0 — 全部通过
#   1 — 任一门禁失败

$ErrorActionPreference = "Stop"
# 使用 go.mod 选定的工具链构建固定版本的检查器，避免系统 PATH 中的旧版不识别新 Go。
$goBin = Join-Path (go env GOROOT) "bin/go.exe"

Write-Host "[1/9] gofmt" -ForegroundColor Cyan
$unformatted = gofmt -l .
if ($LASTEXITCODE -ne 0) { exit 1 }
if ($unformatted) { Write-Host "FAIL: gofmt`n$unformatted" -ForegroundColor Red; exit 1 }

Write-Host "[2/9] go build" -ForegroundColor Cyan
go build ./...
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: go build" -ForegroundColor Red; exit 1 }

Write-Host "[3/9] golangci-lint" -ForegroundColor Cyan
& $goBin run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./... --config "$PSScriptRoot/style/.golangci.yml"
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
& $goBin run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: govulncheck" -ForegroundColor Red; exit 1 }

Write-Host "[7/9] arch-check" -ForegroundColor Cyan
go run .harness/constraints/arch/main.go
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: arch-check" -ForegroundColor Red; exit 1 }

Write-Host "[8/9] oracle-check (R 离线基线 + 可选实时对拍)" -ForegroundColor Cyan
go test ./stats ./cmd/gostats -count=1 -run Oracle -v
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: oracle-check" -ForegroundColor Red; exit 1 }

Write-Host "[9/9] passthrough-check (统计变量透传契约)" -ForegroundColor Cyan
go test ./stats -run TestPassthroughContract
if ($LASTEXITCODE -ne 0) { Write-Host "FAIL: passthrough-check" -ForegroundColor Red; exit 1 }

Write-Host "===== ALL GATES PASSED =====" -ForegroundColor Green