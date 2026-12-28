package typechecker

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

// 'ret' is the expected type for a value that could be returned in this
// statement.
// If this statement shouldn't return anything, 'ret' should be [nil].
func (c *checker) checkStmt(stmt syntax.Stmt, ret types.Type) (err *typeError) {
	if _, ok := c.BadStmts[stmt.ID()]; ok {
		switch stmt := stmt.(type) {
		case syntax.LetStmt:
			c.Context.definePatternVars(stmt.Pat, types.Invalid{})
		}

		return
	}

	switch stmt := stmt.(type) {
	case syntax.ExprStmt:
		_, err = c.inferExpr(stmt.Expr, false)
	case syntax.LetStmt:
		err = c.checkLetStmt(stmt)
	case syntax.AssignStmt:
		err = c.checkAssignStmt(stmt)
	case syntax.BlockStmt:
		err = c.checkBlock(stmt.Stmts, ret, newContext(c.Context))
	case syntax.IfStmt:
		_, err = c.inferExpr(stmt.Condition, true)

		e := c.checkBlock(stmt.ThenBranch, ret, newContext(c.Context))
		if err == nil {
			err = e
		}

		e = c.checkBlock(stmt.ElseBranch, ret, newContext(c.Context))
		if err == nil {
			err = e
		}
	case syntax.WhileStmt:
		_, err = c.inferExpr(stmt.Condition, true)

		e := c.checkBlock(stmt.Block, ret, newContext(c.Context))
		if err == nil {
			err = e
		}
	case syntax.ForNumStmt:
		err = c.checkForNumStmt(stmt, ret)
	case syntax.ForListStmt:
		err = c.checkForListStmt(stmt, ret)
	case syntax.ReturnStmt:
		// Since the resolver didn't mark this as a bad statement, we can be sure
		// that:
		// - any return statement is inside a function;
		// - any return statement has the right amount of values.

		if ret == nil {
			return
		}

		err = c.checkExpr(stmt.Value, ret, "return statement")
	case syntax.ContinueStmt, syntax.BreakStmt:
	case syntax.TypeStmt:
		typ := c.elaborateType(stmt.Value)
		c.Context.defineType(
			stmt.Name.Lexeme,
			types.NewNamed(stmt.Name.Lexeme, typ),
		)
	default:
		panic("Not implemented statement kind to type check.")
	}

	return
}

// 'where' is used to give the context from where this is being called,
// for example it could be "variable declaration", "return statement", etc.
// This makes the error message more helpful:
// - "Value of type number cannot be used as a string in variable declaration."
// - "Value of type number cannot be used as a string in return statement."
func (c *checker) checkExpr(
	expr syntax.Expr,
	expected types.Type,
	where string,
) (err *typeError) {
	switch expr := expr.(type) {
	case syntax.ListExpr:
		err = c.checkListExpr(expr, expected)
	default:
		err = c.checkByInference(expr, expected, where)
	}

	return
}

func (c *checker) checkBlock(
	stmts []syntax.Stmt, ret types.Type, ctx *context,
) (err *typeError) {
	prev := c.Context

	c.Context = ctx
	defer func() { c.Context = prev }()

	for _, stmt := range stmts {
		if e := c.checkStmt(stmt, ret); err == nil {
			err = e
		}
	}

	return
}

func (c *checker) checkLetStmt(stmt syntax.LetStmt) (err *typeError) {
	var typ types.Type
	if stmt.Type != nil {
		typ = c.elaborateType(stmt.Type)
	}

	define := func() {
		c.Context.definePatternVars(stmt.Pat, typ)
	}

	// Just like in the resolver, a function must be able to refer to itself,
	// but a variable must not:
	switch typ.(type) {
	case types.Func:
		define()
	default:
		defer define()
	}

	if stmt.Initializer == nil {
		if typ == nil {
			// There is no way to infer type with no initializer, so a type should've
			// been specified.
			c.reportErrorAt(
				"Expected type in definition with no initializer.",
				stmt.Pat.Location(),
			)
		} else if !typ.Accepts(types.Nil{}) {
			c.reportErrorAt(
				fmt.Sprintf(
					"Variable declaration need initializer because type %s cannot"+
						" be nil.",
					typ,
				),
				stmt.Pat.Location(),
			)
		}
		return
	}

	if typ != nil {
		err = c.checkExpr(stmt.Initializer, typ, "variable declaration")
	} else {
		typ, err = c.inferExpr(stmt.Initializer, true)
	}

	return
}

func (c *checker) checkAssignStmt(stmt syntax.AssignStmt) (err *typeError) {
	var typ types.Type

	switch expr := stmt.LValue.(type) {
	case syntax.VarExpr:
		typ = c.Context.accessVarAt(expr.Name.Lexeme, c.Vars[int(stmt.ID())])
	case syntax.TupleExpr:
		typ, err = c.inferTupleExpr(expr)
		if err != nil {
			typ = types.Invalid{}
		}

		e := c.checkExpr(stmt.RValue, typ, "assignment")
		if err == nil {
			err = e
		}

		return
	case syntax.TupleIdxExpr:
		typ, err = c.inferExpr(expr.Tuple, true)
		if err != nil {
			return
		}

		switch t := typ.(type) {
		case types.Tuple:
			err = c.validateTupleIndexing(t, expr.Idx)
			if err != nil {
				return
			}

			idx := int(expr.Idx.LiteralValue.(float64))
			typ = t.Types[idx]
		default:
			c.reportNoField(typ, expr.Idx)
			err = &typeError{}
			return
		}
	case syntax.ListIdxExpr:
		typ, err = c.inferExpr(expr.List, true)
		if err != nil {
			return
		}

		if t, ok := typ.(types.Named); ok {
			typ = t.BaseType()
		}

		switch t := typ.(type) {
		case types.List:
			var idx types.Type
			idx, err = c.inferExpr(expr.Idx, true)
			if err != nil {
				return
			}

			if !idx.Equals(types.Number{}) {
				c.reportListIdxType(idx, expr.Idx.Location())
				err = &typeError{}
				return
			}

			typ = t.ElementType
		default:
			c.reportTypeToIndex(typ, expr.Idx.Location())
			err = &typeError{}
			return
		}
	default:
		panic("Assignment not implemented for expression kind.")
	}

	e := c.checkExpr(stmt.RValue, typ, "assignment")

	if err == nil {
		err = e
	}

	return
}

func (c *checker) checkForNumStmt(
	stmt syntax.ForNumStmt, ret types.Type,
) (err *typeError) {
	// Helper function to report type errors for start, limit and step values.
	reportInvalidValueType := func(
		valueName string,
		typ types.Type,
		loc syntax.Location,
	) {
		c.reportErrorAt(
			fmt.Sprintf(
				"Expected %s value to be a %s, but got value of type %s instead.",
				valueName, types.Number{}, typ,
			),
			loc,
		)
		err = &typeError{}
	}

	prev := c.Context

	c.Context = newContext(c.Context)
	defer func() { c.Context = prev }()

	var startType types.Type
	startType, err = c.inferExpr(stmt.Start, true)

	if !startType.Equals(types.Number{}) {
		reportInvalidValueType("start", startType, stmt.Start.Location())
	}

	limitType, e := c.inferExpr(stmt.Limit, true)
	if err == nil {
		err = e
	}

	if !limitType.Equals(types.Number{}) {
		reportInvalidValueType("limit", limitType, stmt.Limit.Location())
	}

	var stepType types.Type
	stepType, e = c.inferExpr(stmt.Step, true)
	if err == nil {
		err = e
	}

	if !stepType.Equals(types.Number{}) {
		reportInvalidValueType("step", stepType, stmt.Step.Location())
	}

	c.Context.definePatternVars(stmt.Pat, types.Number{})

	e = c.checkBlock(stmt.Block, ret, newContext(c.Context))
	if err == nil {
		err = e
	}

	return
}

func (c *checker) checkForListStmt(
	stmt syntax.ForListStmt, ret types.Type,
) (err *typeError) {
	prev := c.Context

	c.Context = newContext(c.Context)
	defer func() { c.Context = prev }()

	var list types.Type
	list, err = c.inferExpr(stmt.List, true)

	if !types.IsList(list) {
		c.reportErrorAt(
			fmt.Sprintf("Expected a list, got value of type %s.", list),
			stmt.List.Location(),
		)
		err = &typeError{}
	} else {
		c.Context.definePatternVars(stmt.ValuePat, list.(types.List).ElementType)
	}

	c.Context.definePatternVars(stmt.IndexPat, types.Number{})

	e := c.checkBlock(stmt.Block, ret, newContext(c.Context))
	if err == nil {
		err = e
	}

	return
}

func (c *checker) checkListExpr(
	expr syntax.ListExpr, expected types.Type,
) (err *typeError) {
	for _, elemExpr := range expr.Exprs {
		var elem types.Type
		elem, err = c.inferExpr(elemExpr, true)
		if err != nil {
			return
		}

		expectedElem := expected.(types.List).ElementType

		if expectedElem.Accepts(elem) {
			continue
		}

		c.reportErrorAt(
			fmt.Sprintf(
				"Cannot use value of type %s as %s in list literal.",
				elem, expectedElem,
			),
			elemExpr.Location(),
		)
		err = &typeError{}
	}

	return
}

func (c *checker) checkByInference(
	expr syntax.Expr, expected types.Type, where string,
) (err *typeError) {
	var typ types.Type
	typ, err = c.inferExpr(expr, true)
	if err != nil {
		return
	}

	if !expected.Accepts(typ) {
		c.reportErrorAt(
			fmt.Sprintf(
				"Value of type %s cannot be used as a %s in %s.",
				typ, expected, where,
			),
			expr.Location(),
		)
		err = &typeError{}
		return
	}

	return
}
