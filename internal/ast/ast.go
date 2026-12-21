package ast

// Program represents a single parsed .gsc source file.
type Program struct {
	Package  string
	FileName string
	Enums    []EnumDecl
	Funcs    []FuncDecl
}

// EnumDecl represents a closed sum type.
type EnumDecl struct {
	Name     string
	Line     int
	Variants []Variant
}

// Variant represents a single enum variant (struct or unit).
type Variant struct {
	Name  string
	Field string // empty for unit variants
	Type  string // empty for unit variants
	Line  int
}

// FuncDecl represents a function containing a single match expression (v0.1 vertical slice).
type FuncDecl struct {
	Name      string
	ParamName string
	ParamType string
	Return    string
	Line      int
	Match     MatchExpr
}

// MatchExpr represents an exhaustive match over an enum parameter.
type MatchExpr struct {
	Target string
	Arms   []MatchArm
}

// MatchArm maps a single enum variant to a Go return expression.
type MatchArm struct {
	Variant string
	Bind    string // optional bound variable name
	Expr    string
	Line    int
}

// DemoMatchProgram returns the parsed AST corresponding to testdata/match_ok.gsc
// for the initial vertical slice prior to wiring the full lexer/parser.
func DemoMatchProgram(fileName string) Program {
	return Program{
		Package:  "sample",
		FileName: fileName,
		Enums: []EnumDecl{
			{
				Name: "ParseOutcome",
				Line: 3,
				Variants: []Variant{
					{Name: "Ok", Field: "Value", Type: "string", Line: 4},
					{Name: "Err", Field: "Reason", Type: "string", Line: 5},
					{Name: "Skipped", Line: 6},
				},
			},
		},
		Funcs: []FuncDecl{
			{
				Name:      "summarize",
				ParamName: "o",
				ParamType: "ParseOutcome",
				Return:    "string",
				Line:      9,
				Match: MatchExpr{
					Target: "o",
					Arms: []MatchArm{
						{Variant: "Ok", Bind: "v", Expr: `"ok:" + v.Value`, Line: 11},
						{Variant: "Err", Bind: "r", Expr: `"err:" + r.Reason`, Line: 12},
						{Variant: "Skipped", Expr: `"skip"`, Line: 13},
					},
				},
			},
		},
	}
}
