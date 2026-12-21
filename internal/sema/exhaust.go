package sema

import (
	"fmt"
	"strings"

	"github.com/gosclang/gosc/internal/ast"
)

// CheckExhaustive verifies that every match expression covers all variants
// of its target enum without duplicates or unknown variants.
func CheckExhaustive(p ast.Program) error {
	enums := make(map[string]ast.EnumDecl, len(p.Enums))
	for _, e := range p.Enums {
		enums[e.Name] = e
	}

	for _, fn := range p.Funcs {
		enum, ok := enums[fn.ParamType]
		if !ok {
			return fmt.Errorf("func %s: unknown enum %q", fn.Name, fn.ParamType)
		}
		seen := make(map[string]bool, len(enum.Variants))
		for _, arm := range fn.Match.Arms {
			found := false
			for _, v := range enum.Variants {
				if v.Name == arm.Variant {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("func %s: unknown variant %q for enum %s", fn.Name, arm.Variant, enum.Name)
			}
			if seen[arm.Variant] {
				return fmt.Errorf("func %s: duplicate match arm for variant %q", fn.Name, arm.Variant)
			}
			seen[arm.Variant] = true
		}

		var missing []string
		for _, v := range enum.Variants {
			if !seen[v.Name] {
				missing = append(missing, v.Name)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("func %s: non-exhaustive match on %s; missing: %s",
				fn.Name, enum.Name, strings.Join(missing, ", "))
		}
	}
	return nil
}
