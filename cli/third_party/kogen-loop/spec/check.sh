#!/bin/sh
set -eu
go vet -tags spec ./spec
GOFLAGS=-trimpath go test -count=1 -tags spec ./spec
