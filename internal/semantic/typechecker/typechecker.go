// Package typechecker Checks whether the operations and values used in the
// generated AST are coherent with the language's type system.
package typechecker

import (
	"fmt"
	"slices"
	"strings"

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
	default:
		panic("Not implemented type expression kind to elaborate.")
	}

	c.ElaboratedTypes[typeExpr.ID()] = typ
	return
}

func (c *checker) inferBinaryExpr(
	expr syntax.BinaryExpr,
) (typ types.Type, err *typeError) {
	var l types.Type
	l, err = c.inferExpr(expr.Left, true)
	if err != nil {
		return
	}

	var r types.Type
	r, err = c.inferExpr(expr.Right, true)
	if err != nil {
		return
	}

	typ = l

	undefOpForType := func() {
		c.reportErrorAt(
			fmt.Sprintf(
				"Operator '%s' not defined for %s.", expr.Operator.Lexeme, l,
			),
			expr.Left.Location(),
		)
		err = &typeError{}
	}

	mismatch := func() {
		c.reportErrorAt(
			fmt.Sprintf(
				"Type mismatch (%s and %s) for operator '%s'.",
				l, r, expr.Operator.Lexeme,
			),
			expr.Right.Location(),
		)
		err = &typeError{}
	}

	switch expr.Operator.Kind {
	case syntax.TokenOr, syntax.TokenAnd:
		if !l.Equals(r) {
			typ = types.NewUnion(l, r)
		}
	case syntax.TokenPlus,
		syntax.TokenMinus,
		syntax.TokenStar,
		syntax.TokenSlash:

		if !l.Equals(types.Number{}) && !l.Equals(types.String{}) {
			undefOpForType()
			return
		}

		if !l.Equals(r) {
			mismatch()
			return
		}
	case syntax.TokenEqualEqual,
		syntax.TokenTildeEqual:

		if !l.Equals(r) {
			mismatch()
			return
		}

		typ = types.Bool{}
	case syntax.TokenGreater,
		syntax.TokenLess,
		syntax.TokenGreaterEqual,
		syntax.TokenLessEqual:

		if !l.Equals(types.Number{}) && !l.Equals(types.String{}) {
			undefOpForType()
			return
		}

		if !l.Equals(r) {
			mismatch()
			return
		}

		typ = types.Bool{}
	default:
		panic(
			fmt.Sprintf(
				"Not implemented binary operator to type check: '%s'.",
				expr.Operator.Lexeme,
			),
		)
	}

	return
}

func (c *checker) inferCallExpr(
	expr syntax.CallExpr, valueIsUsed bool,
) (typ types.Type, err *typeError) {
	var calleeType types.Type
	calleeType, err = c.inferExpr(expr.Callee, true)
	if err != nil {
		return
	}

	switch calleeType := calleeType.(type) {
	case types.Func:
		if len(expr.Arguments) < len(calleeType.ParamsType) {
			c.reportErrorAt(
				fmt.Sprintf(
					"Not enough arguments in function call. Expected %d, got %d.",
					len(calleeType.ParamsType), len(expr.Arguments),
				),
				expr.Location(),
			)
			err = &typeError{}
			return
		} else if len(expr.Arguments) > len(calleeType.ParamsType) {
			c.reportErrorAt(
				fmt.Sprintf(
					"Too many arguments in function call. Expected %d, got %d.",
					len(calleeType.ParamsType), len(expr.Arguments),
				),
				expr.Location(),
			)
			err = &typeError{}
			return
		}

		for i, argument := range expr.Arguments {
			var argType types.Type
			argType, err = c.inferExpr(argument, true)

			if calleeType.ParamsType[i].Accepts(argType) {
				continue
			}

			c.reportErrorAt(
				fmt.Sprintf(
					"Cannot pass argument of type %s where %s is expected.",
					argType, calleeType.ParamsType[i],
				),
				expr.Location(),
			)
			err = &typeError{}
		}

		if calleeType.ReturnType == nil && valueIsUsed {
			c.reportErrorAt(
				"The called function has no return, so the call cannot be used as"+
					" a value.",
				expr.Callee.Location(),
			)
			err = &typeError{}
		}

		typ = calleeType.ReturnType
	default:
		c.reportErrorAt(
			fmt.Sprintf(
				"Cannot call expression that evaluates to a %s.", calleeType,
			),
			expr.Callee.Location(),
		)
		err = &typeError{}
	}

	return
}

func (c *checker) inferFuncExpr(
	expr syntax.FuncExpr,
) (typ types.Type, err *typeError) {
	paramsType := make([]types.Type, len(expr.Parameters))

	ctx := newContext(c.Context)

	for i, param := range expr.Parameters {
		paramsType[i] = c.elaborateType(param.Type)
		ctx.defineVar(param.Name.Lexeme, paramsType[i])
	}

	var ret types.Type
	if expr.ReturnType != nil {
		ret = c.elaborateType(expr.ReturnType)
	}

	c.checkBlock(expr.Body, ret, ctx)

	typ = types.NewFunc(paramsType, ret)
	return
}

func (c *checker) validateTupleIndexing(
	tuple types.Tuple, idx syntax.Token,
) (err *typeError) {
	// No leading zeros:
	if len(idx.Lexeme) > 1 && strings.HasPrefix(idx.Lexeme, "0") {
		c.reportNoField(tuple, idx)
		err = &typeError{}
		return
	}

	// No decimal part:
	if strings.Contains(idx.Lexeme, ".") {
		c.reportNoField(tuple, idx)
		err = &typeError{}
		return
	}

	idxValue := int(idx.LiteralValue.(float64))

	// Valid index:
	if idxValue >= len(tuple.Types) {
		c.reportNoField(tuple, idx)
		err = &typeError{}
		return
	}

	return
}

func (c *checker) inferTupleExpr(
	expr syntax.TupleExpr,
) (typ types.Type, err *typeError) {
	tupleTypes := make([]types.Type, len(expr.Exprs))
	for i, tupleExpr := range expr.Exprs {
		var tupleType types.Type
		tupleType, err = c.inferExpr(tupleExpr, true)
		if err != nil {
			return
		}

		tupleTypes[i] = tupleType
	}

	typ = types.NewTuple(tupleTypes...)
	return
}

func (c *checker) inferTupleIdxExpr(
	expr syntax.TupleIdxExpr,
) (typ types.Type, err *typeError) {
	var tuple types.Type
	tuple, err = c.inferExpr(expr.Tuple, true)
	if err != nil {
		return
	}

	if t, ok := tuple.(types.Named); ok {
		tuple = t.BaseType()
	}

	switch tuple := tuple.(type) {
	case types.Tuple:
		err = c.validateTupleIndexing(tuple, expr.Idx)
		if err != nil {
			return
		}

		idx := int(expr.Idx.LiteralValue.(float64))
		typ = tuple.Types[idx]
	default:
		c.reportNoField(tuple, expr.Idx)
		err = &typeError{}
		return
	}

	return
}

func (c *checker) inferExpr(
	expr syntax.Expr, valueIsUsed bool,
) (typ types.Type, err *typeError) {
	switch expr := expr.(type) {
	case syntax.LiteralExpr:
		typ = types.FromLiteral(expr.Value())
	case syntax.UnaryExpr:
		typ, err = c.inferExpr(expr.Operand, true)

		if expr.Operator.Kind == syntax.TokenNot {
			typ = types.Bool{}
		}
	case syntax.BinaryExpr:
		typ, err = c.inferBinaryExpr(expr)
	case syntax.GroupingExpr:
		typ, err = c.inferExpr(expr.Inner, valueIsUsed)
	case syntax.VarExpr:
		typ = c.Context.accessVarAt(expr.Name.Lexeme, c.Vars[int(expr.ID())])
	case syntax.CallExpr:
		typ, err = c.inferCallExpr(expr, valueIsUsed)
	case syntax.FuncExpr:
		typ, err = c.inferFuncExpr(expr)
	case syntax.TypeAssertExpr:
		typ = c.elaborateType(expr.Type)

		var got types.Type
		got, err = c.inferExpr(expr.Value, true)
		if err != nil {
			return
		}

		if !types.Overlaps(typ, got) {
			// TODO: If the specified type accepts the gotten type, there is no
			// check the interpreter would need to do at runtime, so this could be
			// optimized by marking the expression as "ok".

			c.reportErrorAt(
				fmt.Sprintf(
					"Value of type %s can never be a %s.",
					got, typ,
				),
				expr.Value.Location(),
			)
			err = &typeError{}
			return
		}
	case syntax.TypeCheckExpr:
		typ = c.elaborateType(expr.Type)

		var got types.Type
		got, err = c.inferExpr(expr.Value, true)

		if !got.Accepts(typ) {
			c.reportErrorAt(
				fmt.Sprintf(
					"Value of type %s can never be a %s.",
					got, typ,
				),
				expr.Value.Location(),
			)
			err = &typeError{}
			return
		}

		typ = types.Bool{}
	case syntax.TupleExpr:
		typ, err = c.inferTupleExpr(expr)
	case syntax.TupleIdxExpr:
		typ, err = c.inferTupleIdxExpr(expr)
	default:
		panic("Not implemented expression kind to type check.")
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

	var got types.Type
	got, err = c.inferExpr(stmt.Initializer, true)
	if err != nil {
		return
	}

	if typ == nil {
		typ = got
		return
	}

	if !typ.Accepts(got) {
		c.reportErrorAt(
			fmt.Sprintf(
				"Cannot use initializer of type %s where %s is expected"+
					" in variable declaration.",
				typ, got,
			),
			stmt.Initializer.Location(),
		)
		err = &typeError{}
		return
	}

	return
}

func (c *checker) checkAssignStmt(stmt syntax.AssignStmt) (err *typeError) {
	var typ types.Type

	var got types.Type
	got, err = c.inferExpr(stmt.RValue, true)
	if err != nil {
		return
	}

	reportMismatch := func(
		got types.Type,
		typ types.Type,
		loc syntax.Location,
	) {
		c.reportErrorAt(
			fmt.Sprintf(
				"Cannot use value of type %s as %s in assignment.",
				got, typ,
			),
			loc,
		)
		err = &typeError{}
	}

	switch expr := stmt.LValue.(type) {
	case syntax.VarExpr:
		typ = c.Context.accessVarAt(expr.Name.Lexeme, c.Vars[int(stmt.ID())])
	case syntax.TupleExpr:
		typ, err = c.inferTupleExpr(expr)
		if err != nil {
			return
		}

		if !typ.Accepts(got) {
			reportMismatch(got, typ, stmt.RValue.Location())
			return
		}

		typ := typ.(types.Tuple)
		got := got.(types.Tuple)
		for i := range expr.Exprs {
			if !typ.Types[i].Accepts(got.Types[i]) {
				reportMismatch(got.Types[i], typ.Types[i], expr.Exprs[i].Location())
			}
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
	default:
		panic("Assignment not implemented for expression kind.")
	}

	if !typ.Accepts(got) {
		reportMismatch(got, typ, stmt.RValue.Location())
		return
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

	c.Context.defineVar(stmt.Var.Lexeme, types.Number{})

	e = c.checkBlock(stmt.Block, ret, newContext(c.Context))
	if err == nil {
		err = e
	}

	return
}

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
	case syntax.PrintStmt:
		_, err = c.inferExpr(stmt.Expr, true)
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
	case syntax.ReturnStmt:
		// Since the resolver emitted no errors, we can be sure that:
		// - any return statement is inside a function;
		// - any return statement has the right amount of values.

		if ret == nil {
			return
		}

		var typ types.Type
		typ, err = c.inferExpr(stmt.Value, true)

		if !ret.Accepts(typ) {
			c.reportErrorAt(
				fmt.Sprintf(
					"Cannot use value of type %s as %s in return statement.",
					typ, ret,
				),
				stmt.Value.Location(),
			)
			err = &typeError{}
			return
		}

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
