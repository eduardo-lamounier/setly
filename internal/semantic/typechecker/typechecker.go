// Package typechecker Checks whether the operations and values used in the
// generated AST are coherent with the language's type system.
package typechecker

import (
	"fmt"
	"slices"

	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

type checker struct {
	Source   string
	Context  *context
	BadStmts map[syntax.StmtID]struct{}
	Vars     map[int]int
	Types    map[syntax.TypeExprID]int

	ElaboratedTypes map[syntax.TypeExprID]types.Type
	HadError        bool
	Diagnostics     []diagnostics.Diagnostic
}

func (c *checker) reportErrorAt(message string, loc syntax.Location) {
	c.Diagnostics = append(
		c.Diagnostics,
		diagnostics.New(diagnostics.Error, message, loc, c.Source),
	)
	c.HadError = true
}

func (c *checker) reportWarningAt(message string, loc syntax.Location) {
	c.Diagnostics = append(
		c.Diagnostics,
		diagnostics.New(diagnostics.Warning, message, loc, c.Source),
	)
}

func (c *checker) reportNoField(
	typ types.Type,
	field syntax.Token,
) {
	c.reportErrorAt(
		fmt.Sprintf(
			"Type %s has no field '%s'.",
			typ, field.Lexeme,
		),
		field.Location(),
	)
}

func (c *checker) reportTypeToIndex(
	typ types.Type,
	loc syntax.Location,
) {
	c.reportErrorAt(
		fmt.Sprintf("Cannot index value of type %s.", typ),
		loc,
	)
}

func (c *checker) reportListIdxType(
	typ types.Type,
	loc syntax.Location,
) {
	c.reportErrorAt(
		fmt.Sprintf(
			"Cannot use value of type %s as index. Expected a %s.",
			typ, types.Number{},
		),
		loc,
	)
}

type typeError struct{}

// Converts a [syntax.TypeExpr] type representation to a [types.Type] type
// representation.
func (c *checker) elaborateType(typeExpr syntax.TypeExpr) (typ types.Type) {
	switch typeExpr := typeExpr.(type) {
	case syntax.NamedTypeExpr:
		typ = c.Context.accessTypeAt(typeExpr.Name.Lexeme, c.Types[typeExpr.ID()])
	case syntax.UnionTypeExpr:
		unionTypes := make([]types.Type, len(typeExpr.Types))
		for i, unionTypeExpr := range typeExpr.Types {
			unionTypes[i] = c.elaborateType(unionTypeExpr)
		}

		// Merges unions
		// e.g. (number | string) | bool => number | string | bool

		toRemove := make(map[int]struct{})
		toInsert := make(map[int][]types.Type)
		for i, unionType := range unionTypes {
			switch unionType := unionType.(type) {
			case types.Union:
				toRemove[i] = struct{}{}
				toInsert[i] = unionType.Types
			}
		}

		for i := range toRemove {
			unionTypes = slices.Delete(unionTypes, i, i+1)
		}
		for i, unionType := range toInsert {
			unionTypes = slices.Insert(unionTypes, i, unionType...)
		}

		toRemove = make(map[int]struct{})

		for i, unionType := range unionTypes {
			for j, t := range unionTypes[i+1:] {
				if unionType.Equals(t) {
					toRemove[i+j] = struct{}{}
				}
			}
		}

		for i := range toRemove {
			unionTypes = slices.Delete(unionTypes, i, i+1)
		}

		typ = types.NewUnion(unionTypes...)
	case syntax.FuncTypeExpr:
		params := make([]types.Type, len(typeExpr.ParamsType))
		for i, paramTypeExpr := range typeExpr.ParamsType {
			params[i] = c.elaborateType(paramTypeExpr)
		}

		var ret types.Type
		if typeExpr.ReturnType != nil {
			ret = c.elaborateType(typeExpr.ReturnType)
		}

		typ = types.NewFunc(params, ret)
	case syntax.GroupingTypeExpr:
		typ = c.elaborateType(typeExpr.Inner)
	case syntax.TupleTypeExpr:
		tupleTypes := make([]types.Type, len(typeExpr.Types))
		for i, t := range typeExpr.Types {
			tupleTypes[i] = c.elaborateType(t)
		}

		typ = types.NewTuple(tupleTypes...)
	case syntax.ListTypeExpr:
		elem := c.elaborateType(typeExpr.ElementType)
		typ = types.NewList(elem)
	default:
		panic("Not implemented type expression kind to elaborate.")
	}

	c.ElaboratedTypes[typeExpr.ID()] = typ
	return
}

func Check(
	source string,
	stmts []syntax.Stmt,
	badStmts map[syntax.StmtID]struct{},
	vars map[int]int,
	_types map[syntax.TypeExprID]int,
) (map[syntax.TypeExprID]types.Type, bool, []diagnostics.Diagnostic) {
	c := checker{
		Source:          source,
		Context:         globalContext(),
		BadStmts:        badStmts,
		Vars:            vars,
		Types:           _types,
		ElaboratedTypes: make(map[syntax.TypeExprID]types.Type),
	}

	for _, stmt := range stmts {
		_ = c.checkStmt(stmt, nil)
	}

	return c.ElaboratedTypes, c.HadError, c.Diagnostics
}
