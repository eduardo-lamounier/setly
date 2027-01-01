// Package interpreter Defines and implements functions for evaluating
// a simple expression
package interpreter

import (
	"fmt"
	"math"
	"slices"

	"github.com/eduardo-lamounier/setly/internal/native"
	"github.com/eduardo-lamounier/setly/internal/runtime"
	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
)

type interpreter struct {
	Environment     *runtime.Environment
	Vars            map[int]int
	ElaboratedTypes map[syntax.TypeExprID]types.Type
	Opts            Options
}

type Options struct {
	ShowExprStmtsResults bool
}

type completion interface {
	completion()
}

type normalCompletion struct{}

type returnCompletion struct {
	Value runtime.Value
	Type  types.Type
}

type breakCompletion struct{}

type continueCompletion struct{}

func (c returnCompletion) completion()   {}
func (c normalCompletion) completion()   {}
func (c breakCompletion) completion()    {}
func (c continueCompletion) completion() {}

var gl *runtime.Environment = nil

func global() *runtime.Environment {
	if gl == nil {
		gl = runtime.GlobalEnvironment()
		native.Define(gl)
	}

	return gl
}

func (i interpreter) typeFromValue(value runtime.Value) types.Type {
	switch value := value.(type) {
	case runtime.Number:
		return types.Number{}
	case runtime.String:
		return types.String{}
	case runtime.Bool:
		return types.Bool{}
	case runtime.Nil:
		return types.Nil{}
	case runtime.Func:
		paramsType := make([]types.Type, value.Arity())
		for _, param := range value.Declaration.Parameters {
			paramsType = append(paramsType, i.ElaboratedTypes[param.Type.ID()])
		}

		var returnType types.Type
		if value.Declaration.ReturnType != nil {
			returnType = i.ElaboratedTypes[value.Declaration.ReturnType.ID()]
		}

		return types.NewFunc(
			paramsType,
			returnType,
		)
	case runtime.Tuple:
		panic("Didn't implement getting type from tuple in runtime.")
	case runtime.List:
		typs := []types.Type{}

		for _, listType := range value.Types {
			duplicate := slices.ContainsFunc(typs, func(t types.Type) bool {
				return t.Equals(listType)
			})

			if !duplicate {
				typs = append(typs, listType)
			}
		}

		switch len(typs) {
		case 0:
			return types.NewList(types.Never{})
		case 1:
			return types.NewList(typs[0])
		default:
			return types.NewList(types.NewUnion(typs...))
		}
	}

	panic("Invalid runtime value to get a supported type.")
}

func (i interpreter) isTruthy(val runtime.Value) bool {
	switch val := val.(type) {
	case runtime.Nil:
		return false
	case runtime.Bool:
		return bool(val)
	default:
		return true
	}
}

func (i *interpreter) executeBlock(
	stmts []syntax.Stmt, env *runtime.Environment,
) (*runtime.Error, completion) {
	prev := i.Environment

	i.Environment = env
	defer func() { i.Environment = prev }()

	for _, stmt := range stmts {
		if err, compl := i.execute(stmt); err != nil {
			return err, nil
		} else {
			switch compl.(type) {
			case normalCompletion:
				continue
			default:
				return nil, compl
			}
		}
	}

	return nil, normalCompletion{}
}

func (i *interpreter) callFunc(
	line int, function runtime.Func, arguments []runtime.Value,
) (runtime.Value, types.Type, *runtime.Error) {
	environment := runtime.NewEnvironment(function.Closure)

	for idx, param := range function.Declaration.Parameters {
		paramType := i.ElaboratedTypes[param.Type.ID()]
		environment.Define(param.Name.Lexeme, paramType, arguments[idx])
	}

	err, ret := i.executeBlock(function.Declaration.Body, environment)

	if err != nil {
		return nil, nil, err
	}

	switch ret := ret.(type) {
	case returnCompletion:
		return ret.Value, ret.Type, nil
	default:
		if function.Declaration.ReturnType == nil {
			return runtime.Nil{}, types.Nil{}, nil
		}

		return nil, nil, &runtime.Error{
			Line: line,
			Message: fmt.Sprintf(
				"Function exited without returning (expected a %s).",
				i.ElaboratedTypes[function.Declaration.ReturnType.ID()],
			),
		}
	}
}

func (i *interpreter) call(
	line int, callable runtime.Callable, arguments []runtime.Value,
) (runtime.Value, types.Type, *runtime.Error) {
	switch callable := callable.(type) {
	case runtime.Func:
		return i.callFunc(line, callable, arguments)
	case runtime.NativeFunc:
		typs := make([]types.Type, len(arguments))

		for idx, argument := range arguments {
			typs[idx] = i.typeFromValue(argument)
		}

		return callable.Call(line, arguments, typs)
	default:
		panic("Not implemented callable value kind to call.")
	}
}

func (i *interpreter) lookUpVar(
	name syntax.Token, astNodeID int,
) (runtime.Value, types.Type) {
	distance, _ := i.Vars[astNodeID]
	return i.Environment.AccessAt(name.Lexeme, distance)
}

func (i *interpreter) evaluate(
	expr syntax.Expr,
) (runtime.Value, types.Type, *runtime.Error) {
	switch expr := expr.(type) {
	case syntax.UnaryExpr:
		op, typ, err := i.evaluate(expr.Operand)
		if err != nil {
			return nil, nil, err
		}

		switch expr.Operator.Kind {
		case syntax.TokenNot:
			return runtime.Bool(!i.isTruthy(op)), types.Bool{}, nil
		case syntax.TokenMinus:
			return -op.(runtime.Number), typ, nil
		case syntax.TokenPlus:
			return op.(runtime.Number), typ, nil
		default:
			panic("Some unary operator not implemented.")
		}
	case syntax.BinaryExpr:
		l, lty, err := i.evaluate(expr.Left)
		if err != nil {
			return nil, nil, err
		}

		// Returns early in logical expressions depending on what the left side
		// evaluates to:
		switch expr.Operator.Kind {
		case syntax.TokenOr:
			if i.isTruthy(l) {
				return l, lty, nil
			}
		case syntax.TokenAnd:
			if !i.isTruthy(l) {
				return l, lty, nil
			}
		}

		r, rty, err := i.evaluate(expr.Right)
		if err != nil {
			return nil, nil, err
		}

		switch expr.Operator.Kind {
		case syntax.TokenOr:
			// left side is "falsy" if we got here
			return r, rty, nil
		case syntax.TokenAnd:
			// left side is "truthy" if we got here
			return r, rty, nil
		case syntax.TokenPlus:
			switch l.(type) {
			case runtime.Number:
				return l.(runtime.Number) + r.(runtime.Number), lty, nil
			case runtime.String:
				return l.(runtime.String) + r.(runtime.String), lty, nil
			}
		case syntax.TokenMinus:
			return l.(runtime.Number) - r.(runtime.Number), lty, nil
		case syntax.TokenStar:
			if l, ok := l.(runtime.Number); ok {
				return l * r.(runtime.Number), lty, nil
			}

			if !r.(runtime.Number).IsInt() {
				return nil, nil, &runtime.Error{
					Line: expr.Line(),
					Message: fmt.Sprintf(
						"Cannot repeat list %s times, must be an integer.",
						r.(runtime.Number),
					),
				}
			}

			return l.(runtime.List).Repeated(int(r.(runtime.Number))), lty, nil
		case syntax.TokenSlash, syntax.TokenSlashSlash:
			if r.(runtime.Number) == 0 {
				return nil, nil, runtime.DivisionByZeroError(expr.Line())
			}

			res := l.(runtime.Number) / r.(runtime.Number)
			if expr.Operator.Kind == syntax.TokenSlashSlash {
				res = runtime.Number(math.Floor(float64(res)))
			}

			return res, lty, nil
		case syntax.TokenPercent:
			if r.(runtime.Number) == 0 {
				return nil, nil, runtime.DivisionByZeroError(expr.Line())
			}

			l, r := l.(runtime.Number), r.(runtime.Number)
			return runtime.Mod(l, r), nil, nil
		case syntax.TokenGreater:
			return runtime.Bool(l.(runtime.Number) > r.(runtime.Number)),
				types.Bool{},
				nil
		case syntax.TokenLess:
			return runtime.Bool(l.(runtime.Number) < r.(runtime.Number)),
				types.Bool{},
				nil
		case syntax.TokenGreaterEqual:
			return runtime.Bool(l.(runtime.Number) >= r.(runtime.Number)),
				types.Bool{},
				nil
		case syntax.TokenLessEqual:
			return runtime.Bool(l.(runtime.Number) <= r.(runtime.Number)),
				types.Bool{},
				nil
		case syntax.TokenEqualEqual:
			return runtime.Bool(l == r), types.Bool{}, nil
		case syntax.TokenTildeEqual:
			return runtime.Bool(l != r), types.Bool{}, nil
		}

		panic("Some binary operator not implemented.")
	case syntax.LiteralExpr:
		v := runtime.ValueFromLiteral(expr.Value())
		return v, i.typeFromValue(v), nil
	case syntax.GroupingExpr:
		return i.evaluate(expr.Inner)
	case syntax.VarExpr:
		value, typ := i.lookUpVar(expr.Name, int(expr.ID()))
		return value, typ, nil
	case syntax.FuncExpr:
		v := runtime.Func{
			Declaration: expr,
			Closure:     i.Environment,
		}
		return v, i.typeFromValue(v), nil
	case syntax.CallExpr:
		callee, _, err := i.evaluate(expr.Callee)
		if err != nil {
			return nil, nil, err
		}

		var arguments []runtime.Value
		for _, argument := range expr.Arguments {
			v, _, err := i.evaluate(argument)
			if err != nil {
				return nil, nil, err
			}

			arguments = append(arguments, v)
		}

		return i.call(expr.Line(), callee.(runtime.Callable), arguments)
	case syntax.TypeAssertExpr:
		typ := i.ElaboratedTypes[expr.Type.ID()]

		switch valueExpr := expr.Value.(type) {
		case syntax.ListExpr:
			if len(valueExpr.Exprs) == 0 {
				return runtime.List{
					Values: []runtime.Value{},
					Types:  []types.Type{},
				}, typ, nil
			}
		}

		value, got, err := i.evaluate(expr.Value)
		if err != nil {
			return nil, nil, err
		}

		if t, ok := typ.(types.Named); ok {
			typ = t.BaseType()
		}

		if !typ.Accepts(got) {
			return nil, nil, &runtime.Error{
				Line: expr.Line(),
				Message: fmt.Sprintf(
					"Type assertion failed. Expected %s, got %s.",
					typ, got,
				),
			}
		}

		return value, typ, nil
	case syntax.TypeCheckExpr:
		_, got, err := i.evaluate(expr.Value)
		if err != nil {
			return nil, nil, err
		}

		typ := i.ElaboratedTypes[expr.Type.ID()]

		return runtime.Bool(got.Accepts(typ)), types.Bool{}, nil
	case syntax.TupleExpr:
		tupleValues := make([]runtime.Value, len(expr.Exprs))
		tupleTypes := make([]types.Type, len(expr.Exprs))

		for idx, expr := range expr.Exprs {
			v, t, err := i.evaluate(expr)
			if err != nil {
				return nil, nil, err
			}

			tupleValues[idx] = v
			tupleTypes[idx] = t
		}

		tuple := runtime.Tuple{
			Values: tupleValues,
			Types:  tupleTypes,
		}
		return tuple, types.NewTuple(tupleTypes...), nil
	case syntax.TupleIdxExpr:
		tuple, _, err := i.evaluate(expr.Tuple)
		if err != nil {
			return nil, nil, err
		}

		idx := int(expr.Idx.LiteralValue.(float64))

		value, typ := tuple.(runtime.Tuple).Get(idx)
		return value, typ, nil
	case syntax.ListExpr:
		listValues := make([]runtime.Value, len(expr.Exprs))
		listTypes := make([]types.Type, len(expr.Exprs))

		for idx, expr := range expr.Exprs {
			v, t, err := i.evaluate(expr)
			if err != nil {
				return nil, nil, err
			}

			listValues[idx] = v
			listTypes[idx] = t
		}

		list := runtime.List{
			Values: listValues,
			Types:  listTypes,
		}
		return list, i.typeFromValue(list), nil
	case syntax.ListIdxExpr:
		list, _, err := i.evaluate(expr.List)
		if err != nil {
			return nil, nil, err
		}

		idxValue, _, err := i.evaluate(expr.Idx)
		if err != nil {
			return nil, nil, err
		}

		idx := int(idxValue.(runtime.Number))

		value, typ, e := list.(runtime.List).Get(idx)
		if e != nil {
			return nil, nil, &runtime.Error{
				Line:    expr.Line(),
				Message: e.Error(),
			}
		}

		return value, typ, nil
	case syntax.ListSliceExpr:
		list, _, err := i.evaluate(expr.List)
		if err != nil {
			return nil, nil, err
		}

		var left runtime.Value = runtime.Number(0)
		var right runtime.Value = runtime.Number(list.(runtime.List).Len())

		if expr.Left != nil {
			left, _, err = i.evaluate(expr.Left)
			if err != nil {
				return nil, nil, err
			}
		}

		if expr.Right != nil {
			right, _, err = i.evaluate(expr.Right)
			if err != nil {
				return nil, nil, err
			}
		}

		l := int(left.(runtime.Number))
		r := int(right.(runtime.Number))

		value, e := list.(runtime.List).Slice(l, r)
		if e != nil {
			return nil, nil, &runtime.Error{
				Line:    expr.Line(),
				Message: e.Error(),
			}
		}

		return value, i.typeFromValue(value), nil
	default:
		panic("Not implemented expr kind to evaluate.")
	}
}

func (i *interpreter) definePatternVars(
	pat syntax.Pattern, typ types.Type, value runtime.Value,
) {
	switch pat := pat.(type) {
	case syntax.WildPattern:
	case syntax.IdentPattern:
		i.Environment.Define(pat.Name.Lexeme, typ, value)
	case syntax.TuplePattern:
		typ := typ.(types.Tuple)
		if value, ok := value.(runtime.Tuple); ok {
			for idx, pat := range pat.Pats {
				i.definePatternVars(pat, typ.Types[idx], value.Values[idx])
			}

			return
		}

		panic("Cannot define variable(s) from pattern tuple" +
			" if value isn't a tuple value.")
	default:
		panic("Not implemented pattern kind to define variable(s) from.")
	}
}

func (i *interpreter) assignPatternVarsTo(
	pat syntax.Pattern, typ types.Type, value runtime.Value,
) {
	switch pat := pat.(type) {
	case syntax.WildPattern:
	case syntax.IdentPattern:
		i.Environment.Assign(pat.Name.Lexeme, typ, value)
	case syntax.TuplePattern:
		typ := typ.(types.Tuple)
		if value, ok := value.(runtime.Tuple); ok {
			for idx, pat := range pat.Pats {
				i.assignPatternVarsTo(pat, typ.Types[idx], value.Values[idx])
			}

			return
		}

		panic("Cannot assign variable(s) from pattern tuple" +
			" to value that isn't a tuple value.")
	default:
		panic("Not implemented pattern kind to assign variable(s) to value.")
	}
}

func (i *interpreter) assignExprTo(
	expr syntax.Expr, typ types.Type, value runtime.Value,
) (*runtime.Error, completion) {
	switch expr := expr.(type) {
	case syntax.VarExpr:
		distance := i.Vars[int(expr.ID())]
		i.Environment.AssignAt(expr.Name.Lexeme, typ, value, distance)
	case syntax.TupleExpr:
		value := value.(runtime.Tuple)
		typ := typ.(types.Tuple)

		for idx, expr := range expr.Exprs {
			i.assignExprTo(expr, typ.Types[idx], value.Values[idx])
		}
	case syntax.TupleIdxExpr:
		tuple, _, err := i.evaluate(expr.Tuple)
		if err != nil {
			return err, nil
		}

		idx := int(expr.Idx.LiteralValue.(float64))
		t := tuple.(runtime.Tuple)
		t.Set(idx, value, typ)
	case syntax.ListIdxExpr:
		list, _, err := i.evaluate(expr.List)
		if err != nil {
			return err, nil
		}

		idx, _, err := i.evaluate(expr.Idx)
		if err != nil {
			return err, nil
		}

		idxv := int(idx.(runtime.Number))
		list.(runtime.List).Values[idxv] = value
		list.(runtime.List).Types[idxv] = typ
	default:
		panic("Not implemented expression to assign value to.")
	}

	return nil, normalCompletion{}
}

func (i *interpreter) execute(
	stmt syntax.Stmt,
) (*runtime.Error, completion) {
	if stmt == nil {
		panic("Tried running no statement.")
	}

	switch stmt := stmt.(type) {
	case syntax.ExprStmt:
		value, typ, err := i.evaluate(stmt.Expr)
		if err != nil {
			return err, nil
		}

		if i.Opts.ShowExprStmtsResults && value != nil {
			fmt.Printf("- %s : (%s)\n", value, typ)
		}
	case syntax.LetStmt:
		var value runtime.Value = runtime.Nil{}
		var typ types.Type = types.Nil{}

		if stmt.Initializer != nil {
			var err *runtime.Error

			value, typ, err = i.evaluate(stmt.Initializer)
			if err != nil {
				return err, nil
			}
		}

		i.definePatternVars(stmt.Pat, typ, value)
	case syntax.TypeStmt:
	case syntax.AssignStmt:
		value, typ, err := i.evaluate(stmt.RValue)
		if err != nil {
			return err, nil
		}

		return i.assignExprTo(stmt.LValue, typ, value)
	case syntax.BlockStmt:
		return i.executeBlock(stmt.Stmts, runtime.NewEnvironment(i.Environment))
	case syntax.IfStmt:
		condition, _, err := i.evaluate(stmt.Condition)
		if err != nil {
			return err, nil
		}

		var compl completion = normalCompletion{}

		if i.isTruthy(condition) {
			err, compl = i.executeBlock(
				stmt.ThenBranch,
				runtime.NewEnvironment(i.Environment),
			)
		} else if stmt.ElseBranch != nil {
			err, compl = i.executeBlock(
				stmt.ElseBranch,
				runtime.NewEnvironment(i.Environment),
			)
		}

		if err != nil {
			return err, nil
		}

		return nil, compl
	case syntax.WhileStmt:
		for {
			cond, _, err := i.evaluate(stmt.Condition)
			if err != nil {
				return err, nil
			}

			if !i.isTruthy(cond) {
				break
			}

			var compl completion
			err, compl = i.executeBlock(
				stmt.Block,
				runtime.NewEnvironment(i.Environment),
			)

			if err != nil {
				return err, nil
			}

			switch compl.(type) {
			case breakCompletion:
				return nil, normalCompletion{}
			case returnCompletion:
				return nil, compl
			}
		}
	case syntax.ForNumStmt:
		prev := i.Environment

		i.Environment = runtime.NewEnvironment(i.Environment)
		defer func() { i.Environment = prev }()

		start, _, err := i.evaluate(stmt.Start)
		if err != nil {
			return err, nil
		}

		i.definePatternVars(stmt.Pat, types.Number{}, start)

		limit, _, err := i.evaluate(stmt.Limit)
		if err != nil {
			return err, nil
		}

		step, _, err := i.evaluate(stmt.Step)
		if err != nil {
			return err, nil
		}

		isUpperLimit := limit.(runtime.Number) > start.(runtime.Number)

		v := start.(runtime.Number)

		// non-inclusive
		stop := func() bool {
			if isUpperLimit {
				return v >= limit.(runtime.Number)
			} else {
				return v <= limit.(runtime.Number)
			}
		}

		for !stop() {
			err, compl := i.executeBlock(
				stmt.Block, runtime.NewEnvironment(i.Environment),
			)

			if err != nil {
				return err, nil
			}

			switch compl.(type) {
			case breakCompletion:
				return nil, normalCompletion{}
			case returnCompletion:
				return nil, compl
			}

			v += step.(runtime.Number)
			i.assignPatternVarsTo(stmt.Pat, types.Number{}, v)
		}
	case syntax.ForListStmt:
		prev := i.Environment

		i.Environment = runtime.NewEnvironment(i.Environment)
		defer func() { i.Environment = prev }()

		l, _, err := i.evaluate(stmt.List)
		if err != nil {
			return err, nil
		}

		list := l.(runtime.List)

		if list.Len() == 0 {
			break
		}

		first, _, _ := list.Get(0)

		i.definePatternVars(
			stmt.IndexPat,
			types.Number{},
			runtime.Number(0),
		)

		i.definePatternVars(
			stmt.ValuePat,
			i.typeFromValue(first),
			first, // Could be anything, since it's overwritten anyway
		)

		for idx := 0; idx < list.Len(); idx++ {
			v, t, _ := list.Get(idx)

			i.assignPatternVarsTo(stmt.ValuePat, t, v)
			i.assignPatternVarsTo(stmt.IndexPat, types.Number{}, runtime.Number(idx))

			err, compl := i.executeBlock(
				stmt.Block, runtime.NewEnvironment(i.Environment),
			)

			if err != nil {
				return err, nil
			}

			switch compl.(type) {
			case breakCompletion:
				return nil, normalCompletion{}
			case returnCompletion:
				return nil, compl
			}
		}
	case syntax.ReturnStmt:
		if stmt.Value == nil {
			return nil, returnCompletion{Value: runtime.Nil{}}
		}

		v, t, err := i.evaluate(stmt.Value)
		if err != nil {
			return err, nil
		}

		return nil, returnCompletion{Value: v, Type: t}
	case syntax.BreakStmt:
		return nil, breakCompletion{}
	case syntax.ContinueStmt:
		return nil, continueCompletion{}
	default:
		panic("Not implemented stmt kind to execute.")
	}

	return nil, normalCompletion{}
}

func Interpret(
	stmts []syntax.Stmt,
	vars map[int]int,
	elaboratedTypes map[syntax.TypeExprID]types.Type,
	opts Options,
) *runtime.Error {
	i := interpreter{
		Environment:     global(),
		ElaboratedTypes: elaboratedTypes,
		Vars:            vars,
		Opts:            opts,
	}

	for _, stmt := range stmts {
		if err, _ := i.execute(stmt); err != nil {
			return err
		}
	}

	return nil
}
