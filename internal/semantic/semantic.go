// Package semantic TODO: Add package description
package semantic

import (
	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/semantic/resolver"
	"github.com/eduardo-lamounier/setly/internal/semantic/typechecker"
	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

func Analyze(
	source string,
	stmts []syntax.Stmt,
) (
	vars map[any]int,
	elaboratedTypes map[syntax.TypeExprID]types.Type,
	hadError bool,
	ds []diagnostics.Diagnostic,
) {
	badStmts := make(map[syntax.StmtID]struct{})

	vars, types, hadError, ds := resolver.Resolve(source, stmts, badStmts)

	elaboratedTypes, hadErrorTc, dsTc := typechecker.Check(source, stmts, badStmts, vars, types)

	ds = append(ds, dsTc...)

	hadError = hadError || hadErrorTc

	return
}
