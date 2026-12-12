// Package nogroupedparameters reports names that share one written type in a
// type parameter list, a parameter list or a result list, and fixes each
// report by writing the type after every name.
//
// `func F[V, R any](a, b int) (x, y error)` declares six names and writes
// three types; a reader, or a tool that edits text, must find the end of each
// group to learn a name's type, and changing a group's type changes every
// name in it. Written out, `func F[V any, R any](a int, b int) (x error, y
// error)`, each name's type stands beside it.
//
// It reads every function declaration, function literal, function type and
// interface method, and every generic type declaration. Struct fields are
// out of its reach, as are generated files, which their generator writes.
//
// Every report carries a fix, which inserts the group's type after each name
// but the last: `a, b int` becomes `a int, b int`. The fix changes how the
// code is written, never what it means, and keeps any comment between the
// names where it was.
package nogroupedparameters

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// NewAnalyzer returns the analyzer.
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "nogroupedparameters",
		Doc:              "reports names that share one written type in a type parameter, parameter or result list, and fixes each by writing the type after every name",
		Requires:         nil,
		URL:              "",
		Flags:            *flag.NewFlagSet("nogroupedparameters", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run:              run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if ast.IsGenerated(file) {
			continue
		}
		var err error
		ast.Inspect(file, func(node ast.Node) bool {
			if err != nil {
				return false
			}
			err = checkNode(pass, node)
			return true
		})
		if err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// checkNode reports the grouped names in the field lists node declares.
func checkNode(pass *analysis.Pass, node ast.Node) error {
	switch n := node.(type) {
	case *ast.FuncType:
		return checkLists(pass, n.TypeParams, n.Params, n.Results)
	case *ast.TypeSpec:
		return checkLists(pass, n.TypeParams)
	}
	return nil
}

func checkLists(pass *analysis.Pass, lists ...*ast.FieldList) error {
	for _, list := range lists {
		if list == nil {
			continue
		}
		if err := checkList(pass, list); err != nil {
			return err
		}
	}
	return nil
}

func checkList(pass *analysis.Pass, list *ast.FieldList) error {
	for _, field := range list.List {
		if len(field.Names) < 2 {
			continue
		}
		if err := reportGroup(pass, field); err != nil {
			return err
		}
	}
	return nil
}

// reportGroup reports field, whose names share its type, with the fix that
// writes the type after each name but the last.
func reportGroup(pass *analysis.Pass, field *ast.Field) error {
	var typeText bytes.Buffer
	if err := format.Node(&typeText, pass.Fset, field.Type); err != nil {
		return fmt.Errorf("printing the type at %s: %w", pass.Fset.Position(field.Type.Pos()), err)
	}

	names := make([]string, 0, len(field.Names))
	written := make([]string, 0, len(field.Names))
	edits := make([]analysis.TextEdit, 0, len(field.Names)-1)
	for i, name := range field.Names {
		names = append(names, name.Name)
		written = append(written, name.Name+" "+typeText.String())
		if i < len(field.Names)-1 {
			edits = append(edits, analysis.TextEdit{
				Pos:     name.End(),
				End:     name.End(),
				NewText: []byte(" " + typeText.String()),
			})
		}
	}

	pass.Report(analysis.Diagnostic{
		Pos:      field.Pos(),
		End:      field.End(),
		Category: "",
		Message: fmt.Sprintf("%s share one written type; write it after each name: %s",
			strings.Join(names, ", "), strings.Join(written, ", ")),
		URL: "",
		SuggestedFixes: []analysis.SuggestedFix{{
			Message:   "Write the type after each name",
			TextEdits: edits,
		}},
		Related: nil,
	})
	return nil
}
