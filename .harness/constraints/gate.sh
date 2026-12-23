#!/usr/bin/env bash
# gostats 全量门禁 — Linux/macOS
# 用法：bash .harness/constraints/gate.sh
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"
GO_BIN="$(go env GOROOT)/bin/go"

echo "[1/9] gofmt"
unformatted="$(gofmt -l .)"
if [[ -n "$unformatted" ]]; then printf "FAIL: gofmt\n%s\n" "$unformatted"; exit 1; fi

echo "[2/9] go build"
go build ./...

echo "[3/9] golangci-lint"
"$GO_BIN" run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./... --config .harness/constraints/style/.golangci.yml

echo "[4/9] go vet"
go vet ./...

echo "[5/9] go test + coverage"
go test ./... -coverprofile=coverage.out
pct="$(go tool cover -func=coverage.out | awk '/^total:/ {gsub(/[^.0-9]/, "", $NF); print $NF}')"
if (( $(awk -v p="$pct" 'BEGIN{print (p<60)}') )); then echo "FAIL: coverage ${pct}% < 60%"; rm -f coverage.out; exit 1; fi
rm -f coverage.out

echo "[6/9] govulncheck"
"$GO_BIN" run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

echo "[7/9] arch-check"
go run .harness/constraints/arch/main.go

echo "[8/9] oracle-check (R 离线基线 + 可选实时对拍)"
go test ./stats ./cmd/gostats -count=1 -run Oracle -v

echo "[9/9] passthrough-check (统计变量透传契约)"
go test ./stats -run TestPassthroughContract

echo "===== ALL GATES PASSED ====="