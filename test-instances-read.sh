#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
gofmt -w services/inventory/main.go services/inventory/instance_read.go services/inventory/instance_read_test.go
go test -count=1 ./...
printf 'WEB-3a.2d instance API tests passed.\n'
