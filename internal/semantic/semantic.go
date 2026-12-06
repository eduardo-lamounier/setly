// Package semantic TODO: Add package description
package semantic

import (
	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/resolver"
	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/typechecker"
)

func Analyze(
	source string,
	stmts []syntax.Stmt,
) (vars map[any]int, hadError bool, ds []diagnostics.Diagnostic) {
	badStmts, vars, types, hadError, ds := resolver.Resolve(source, stmts)

	hadErrorTc, dsTc := typechecker.Check(source, stmts, badStmts, vars, types)

	ds = append(ds, dsTc...)

	hadError = hadError || hadErrorTc

	return
}
