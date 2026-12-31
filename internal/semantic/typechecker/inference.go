package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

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

		switch valueExpr := expr.Value.(type) {
		case syntax.ListExpr:
			if types.IsList(typ) && len(valueExpr.Exprs) == 0 {
				return
			}
		}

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
	case syntax.ListExpr:
		typ, err = c.inferListExpr(expr)
	case syntax.ListIdxExpr:
		var list types.Type
		list, err = c.inferExpr(expr.List, true)
		if err != nil {
			return
		}

		if t, ok := list.(types.Named); ok {
			list = t.BaseType()
		}

		switch list := list.(type) {
		case types.List:
			err = c.checkExpr(expr.Idx, types.Number{}, "list indexing")
			typ = list.ElementType
		default:
			c.reportTypeToIndex(list, expr.List.Location())
			err = &typeError{}
		}
	case syntax.ListSliceExpr:
		var list types.Type
		list, err = c.inferExpr(expr.List, true)
		if err != nil {
			return
		}

		if t, ok := list.(types.Named); ok {
			list = t.BaseType()
		}

		switch list := list.(type) {
		case types.List:
			if expr.Left != nil {
				err = c.checkExpr(expr.Left, types.Number{}, "list slicing")
			}

			if expr.Right != nil {
				e := c.checkExpr(expr.Right, types.Number{}, "list slicing")
				if err == nil {
					err = e
				}
			}

			typ = list
		default:
			c.reportTypeToSlice(list, expr.List.Location())
		}
	default:
		panic("Not implemented expression kind to type check.")
	}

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
		syntax.TokenSlash,
		syntax.TokenSlashSlash,
		syntax.TokenPercent:

		if !l.Equals(types.Number{}) && !l.Equals(types.String{}) {
			undefOpForType()
			return
		}

		if !l.Equals(r) {
			mismatch()
			return
		}
	case syntax.TokenStar:
		if types.IsList(l) {
			if !r.Equals(types.Number{}) {
				mismatch()
				return
			}

			return
		}

		if !l.Equals(types.Number{}) && !l.Equals(types.String{}) {
			undefOpForType()
			return
		}

		if !l.Equals(r) {
			mismatch()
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

func (c *checker) inferListExpr(
	expr syntax.ListExpr,
) (typ types.Type, err *typeError) {
	typs := []types.Type{}

	for _, listExpr := range expr.Exprs {
		var listType types.Type
		listType, err = c.inferExpr(listExpr, true)
		if err != nil {
			return
		}

		duplicate := slices.ContainsFunc(typs, func(t types.Type) bool {
			return t.Equals(listType)
		})

		if !duplicate {
			typs = append(typs, listType)
		}
	}

	switch len(typs) {
	case 0:
		c.reportErrorAt(
			"Cannot infer type from empty list literal.",
			expr.Location(),
		)
		err = &typeError{}
	case 1:
		typ = types.NewList(typs[0])
	default:
		typ = types.NewList(types.NewUnion(typs...))
	}

	return
}
