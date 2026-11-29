#!/usr/bin/env bash
# Local equivalent of .github/workflows/ci.yml.
# Linux/WSL is recommended because the race detector needs a C toolchain.
set -euo pipefail

echo "== gofmt =="
test -z "$(gofmt -l cmd internal tests scripts)"

echo "== build =="
go build ./...

echo "== vet =="
go vet ./...

echo "== unit =="
go test ./internal/... -count=1

if command -v gcc >/dev/null 2>&1; then
  echo "== race =="
  CGO_ENABLED=1 go test -race ./internal/... -count=1
else
  echo "SKIP race: gcc not available"
fi

if [[ -n "${NOTARYOS_TEST_DSN:-}" ]]; then
  echo "== integration MySQL =="
  go test ./tests -count=1 -v
else
  echo "SKIP integration: NOTARYOS_TEST_DSN not set"
fi

echo "== govulncheck =="
go run golang.org/x/vuln/cmd/govulncheck@latest ./...

echo "== staticcheck =="
go run honnef.co/go/tools/cmd/staticcheck@latest ./...

echo "== gosec high =="
go run github.com/securego/gosec/v2/cmd/gosec@latest -severity=high ./...

echo "CI local: PASS"
