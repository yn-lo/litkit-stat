#!/usr/bin/env bash
# gostats 全量门禁 — Linux/macOS
# 用法：bash .harness/constraints/gate.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

echo "[1/9] gofmt"
if ! gofmt -l . | grep -q .; then :; else echo "FAIL: gofmt"; gofmt -l .; exit 1; fi

echo "[2/9] go build"
go build ./...

echo "[3/9] golangci-lint"
golangci-lint run ./... --config .harness/constraints/style/.golangci.yml

echo "[4/9] go vet"
go vet ./...

echo "[5/9] go test + coverage"
go test ./... -coverprofile=coverage.out
pct="$(go tool cover -func=coverage.out | awk '/^total:/ {gsub(/[^.0-9]/, "", $NF); print $NF}')"
if (( $(awk -v p="$pct" 'BEGIN{print (p<60)}') )); then echo "FAIL: coverage ${pct}% < 60%"; rm -f coverage.out; exit 1; fi
rm -f coverage.out

echo "[6/9] govulncheck"
govulncheck ./...

echo "[7/9] arch-check"
go run .harness/constraints/arch/main.go

echo "[8/9] oracle-check (R 对拍)"
if ! command -v Rscript >/dev/null 2>&1; then
    echo "SKIP: 未检测到 Rscript，跳过 oracle 对拍（优雅降级）。CI 服务器应装 R 跑全量。"
else
    go test ./... -run Oracle
fi

echo "[9/9] passthrough-check (统计变量透传契约)"
go test ./stats -run TestPassthroughContract

echo "===== ALL GATES PASSED ====="