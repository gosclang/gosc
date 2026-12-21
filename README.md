# gosc

Source-to-source compiler and CLI for **gosclang**—an expressive, statically typed language that compiles to clean, idiomatic, `gofmt`-ready Go.

- Website: https://gosclang.com
- Organization: https://github.com/gosclang

## Vertical Slice (v0.1 Starter)

This starter scaffold implements a minimal, deterministic pipeline:

```text
.gsc source -> lexer/parser -> exhaustiveness check -> Go emitter (//line + go/format) -> *_gsc.go
```

## Quick Start

```bash
# Run unit & golden-file tests
go test ./...

# Type-check / verify match exhaustiveness
go run ./cmd/gosc check ./testdata

# Emit *_gsc.go files formatted with go/format
go run ./cmd/gosc emit ./testdata
```

## Layout

```text
.
├── cmd/gosc/main.go             # CLI: check, emit, version
├── internal/
│   ├── ast/ast.go               # Minimal AST for enum, fn, match
│   ├── emit/go_emit.go          # Lowers AST to idiomatic Go + //line directives
│   ├── emit/emit_test.go        # Golden-file test verifying match_ok.gsc
│   └── sema/exhaust.go          # Exhaustiveness checker for match statements
├── testdata/
│   ├── match_ok.gsc             # Sample .gsc input
│   └── match_ok.go.golden       # Expected emitted Go output
└── .github/workflows/ci.yml     # go test, gofmt, go vet
```
