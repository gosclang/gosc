# Contributing to gosc

Thanks for your interest in contributing to **gosclang** (`gosc`).

## Prerequisites

- **Go 1.24** or newer (`go version`)
- Standard Git workflow (LF line endings are enforced via `.gitattributes`)

## Local Verification

Before opening a pull request, run the same checks enforced in CI:

```bash
go test -v ./...
go vet ./...
gofmt -d .
```

## Guidelines

1. **Preserve `//line` directives.** Emitted `*_gsc.go` output must stay mapped back to source `.gsc` lines so stack traces and `go test` remain accurate.
2. **Keep golden tests updated.** Any change to lowering rules or formatting must update the corresponding `testdata/*.go.golden` fixtures.
3. **Keep generated Go idiomatic.** Prefer zero runtime bloat and clean, readable Go output that passes `gofmt -d` with zero diff.
4. **Keep scope focused.** Discuss new syntax or breaking lowering changes in an issue before opening a large PR.

## Community Standards

This repository follows the organization-wide [Code of Conduct](https://github.com/gosclang/.github/blob/main/CODE_OF_CONDUCT.md) and [Security Policy](https://github.com/gosclang/.github/blob/main/SECURITY.md).
