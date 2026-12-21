package emit_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gosclang/gosc/internal/ast"
	"github.com/gosclang/gosc/internal/emit"
	"github.com/gosclang/gosc/internal/sema"
)

func TestGoldenMatchOK(t *testing.T) {
	prog := ast.DemoMatchProgram("match_ok.gsc")

	if err := sema.CheckExhaustive(prog); err != nil {
		t.Fatalf("expected exhaustive match, got error: %v", err)
	}

	got, err := emit.GoSource(prog)
	if err != nil {
		t.Fatalf("emit failed: %v", err)
	}

	goldenPath := filepath.Join("..", "..", "testdata", "match_ok.go.golden")
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden file: %v", err)
	}

	if string(got) != string(want) {
		t.Fatalf("golden mismatch\n--- GOT ---\n%s\n--- WANT ---\n%s", got, want)
	}
}

func TestNonExhaustiveRejected(t *testing.T) {
	prog := ast.DemoMatchProgram("match_ok.gsc")
	// Drop the Skipped arm.
	prog.Funcs[0].Match.Arms = prog.Funcs[0].Match.Arms[:2]

	if err := sema.CheckExhaustive(prog); err == nil {
		t.Fatal("expected error for non-exhaustive match, got nil")
	}
}