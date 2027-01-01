// Package resolver Defines and implements functions for resolving expressions
// and statements
package resolver

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/native"
	"github.com/eduardo-lamounier/setly/internal/syntax"
	"github.com/eduardo-lamounier/setly/internal/types"
	"github.com/eduardo-lamounier/setly/internal/util/stack"
)

type scope struct {
	Vars  map[string]struct{}
	Types map[string]struct{}
}

func newScope() scope {
	return scope{
		Vars:  make(map[string]struct{}),
		Types: make(map[string]struct{}),
	}
}

var (
	global = newScope()
	scopes = stack.New(global)
	vars   = make(map[int]int)
	typs   = make(map[syntax.TypeExprID]int)
)

type resolver struct {
	Source string
	Scopes stack.Stack[scope]

	EnclosingFunc *funcInfo
	InsideLoop    bool
	CurrentStmt   syntax.Stmt

	// Stores the statements the resolver found an error so that the type checker
	// doesn't try to check it afterwards.
	BadStmts map[syntax.StmtID]struct{}
	// Uses 'int' as key so that both expression and statement IDs can be used.
	// (requires explicit conversion from 'ExprID' and 'StmtID' to 'int')
	Vars        map[int]int
	Types       map[syntax.TypeExprID]int
	HadError    bool
	Diagnostics []diagnostics.Diagnostic
}

type funcInfo struct {
	Returns bool
}

type resolvingError struct{}

func (r *resolver) reportErrorAt(message string, loc syntax.Location) {
	r.HadError = true
	r.BadStmts[r.CurrentStmt.ID()] = struct{}{}

	r.Diagnostics = append(
		r.Diagnostics,
		diagnostics.New(diagnostics.Error, message, loc, r.Source),
	)
}

func (r *resolver) reportWarningAt(message string, loc syntax.Location) {
	r.Diagnostics = append(
		r.Diagnostics,
		diagnostics.New(diagnostics.Warning, message, loc, r.Source),
	)
}

func (r *resolver) beginScope() {
	r.Scopes.Push(newScope())
}

func (r *resolver) endScope() {
	r.Scopes.Pop()
}

func (r *resolver) defineVar(name string) {
	if r.Scopes.Empty() {
		panic(
			fmt.Sprintf(
				"No scope to define '%s'. Where is the global scope?",
				name,
			),
		)
	}

	scope := r.Scopes.Top()
	scope.Vars[name] = struct{}{}
}

func (r *resolver) defineType(name string) {
	if r.Scopes.Empty() {
		panic(
			fmt.Sprintf(
				"No scope to define '%s'. Where is the global scope?",
				name,
			),
		)
	}

	scope := r.Scopes.Top()
	scope.Types[name] = struct{}{}
}

func (r *resolver) resolveVar(
	astNodeID int, name syntax.Token,
) *resolvingError {
	for i, scope := range r.Scopes.TopToBottom() {
		if _, ok := scope.Vars[name.Lexeme]; ok {
			r.Vars[astNodeID] = r.Scopes.Count() - i - 1
			return nil
		}
	}

	r.reportErrorAt(fmt.Sprintf("Undefined '%s'.", name.Lexeme), name.Location())
	return &resolvingError{}
}

func (r *resolver) resolveExpr(expr syntax.Expr) (err *resolvingError) {
	switch expr := expr.(type) {
	case syntax.LiteralExpr:
	case syntax.VarExpr:
		err = r.resolveVar(int(expr.ID()), expr.Name)
	case syntax.UnaryExpr:
		err = r.resolveExpr(expr.Operand)
	case syntax.BinaryExpr:
		err = r.resolveExpr(expr.Left)
		e := r.resolveExpr(expr.Right)

		if err == nil {
			err = e
		}
	case syntax.GroupingExpr:
		err = r.resolveExpr(expr.Inner)
	case syntax.FuncExpr:
		r.beginScope()
		prevEnclosingFunc := r.EnclosingFunc
		wereInsideLoop := r.InsideLoop
		r.EnclosingFunc = &funcInfo{
			Returns: expr.ReturnType != nil,
		}
		r.InsideLoop = false

		defer func() {
			r.endScope()
			r.EnclosingFunc = prevEnclosingFunc
			r.InsideLoop = wereInsideLoop
		}()

		seenNames := make(map[string]struct{})
		for _, param := range expr.Parameters {
			if _, seen := seenNames[param.Name.Lexeme]; seen {
				r.reportErrorAt(
					fmt.Sprintf(
						"'%s' redeclarated in this parameter list.",
						param.Name.Lexeme,
					),
					param.Name.Location(),
				)
				err = &resolvingError{}
				break
			}

			r.defineVar(param.Name.Lexeme)
			seenNames[param.Name.Lexeme] = struct{}{}
		}
		e := r.resolveAll(expr.Body)

		if err == nil {
			err = e
		}
	case syntax.CallExpr:
		err = r.resolveExpr(expr.Callee)

		for _, argument := range expr.Arguments {
			e := r.resolveExpr(argument)
			if err == nil {
				err = e
			}
		}
	case syntax.TypeAssertExpr:
		err = r.resolveExpr(expr.Value)

		e := r.resolveTypeExpr(expr.Type)
		if err == nil {
			err = e
		}
	case syntax.TypeCheckExpr:
		err = r.resolveExpr(expr.Value)

		e := r.resolveTypeExpr(expr.Type)
		if err == nil {
			err = e
		}
	case syntax.TupleExpr:
		for _, tupleExpr := range expr.Exprs {
			e := r.resolveExpr(tupleExpr)
			if err == nil {
				err = e
			}
		}
	case syntax.TupleIdxExpr:
		err = r.resolveExpr(expr.Tuple)
	case syntax.ListExpr:
		for _, listExpr := range expr.Exprs {
			e := r.resolveExpr(listExpr)
			if err == nil {
				err = e
			}
		}
	case syntax.ListIdxExpr:
		err = r.resolveExpr(expr.List)

		e := r.resolveExpr(expr.Idx)
		if err == nil {
			err = e
		}
	case syntax.ListSliceExpr:
		err = r.resolveExpr(expr.List)

		if expr.Left != nil {
			e := r.resolveExpr(expr.Left)
			if err == nil {
				err = e
			}
		}

		if expr.Right != nil {
			e := r.resolveExpr(expr.Right)
			if err == nil {
				err = e
			}
		}
	default:
		panic("Not implemented expression kind to resolve.")
	}

	return
}

func (r *resolver) resolveType(
	typeExpr syntax.TypeExpr, name syntax.Token,
) *resolvingError {
	for i, scope := range r.Scopes.TopToBottom() {
		if _, ok := scope.Types[name.Lexeme]; ok {
			r.Types[typeExpr.ID()] = r.Scopes.Count() - i - 1
			return nil
		}
	}

	r.reportErrorAt(fmt.Sprintf("Undefined type '%s'.", name.Lexeme), name.Location())
	return &resolvingError{}
}

func (r *resolver) definePatternVars(pat syntax.Pattern) {
	switch pat := pat.(type) {
	case syntax.WildPattern:
	case syntax.IdentPattern:
		r.defineVar(pat.Name.Lexeme)
	case syntax.TuplePattern:
		for _, pat := range pat.Pats {
			r.definePatternVars(pat)
		}
	default:
		panic("Not implemented pattern kind to define variable(s) from.")
	}
}

func (r *resolver) resolveTypeExpr(
	typeExpr syntax.TypeExpr,
) (err *resolvingError) {
	switch typeExpr := typeExpr.(type) {
	case syntax.NamedTypeExpr:
		err = r.resolveType(typeExpr, typeExpr.Name)
	case syntax.UnionTypeExpr:
		for _, typ := range typeExpr.Types {
			e := r.resolveTypeExpr(typ)

			if err == nil {
				err = e
			}
		}
	case syntax.FuncTypeExpr:
		for _, param := range typeExpr.ParamsType {
			e := r.resolveTypeExpr(param)

			if err == nil {
				err = e
			}
		}

		var e *resolvingError
		if typeExpr.ReturnType != nil {
			e = r.resolveTypeExpr(typeExpr.ReturnType)
		}

		if err == nil {
			err = e
		}
	case syntax.GroupingTypeExpr:
		err = r.resolveTypeExpr(typeExpr.Inner)
	case syntax.TupleTypeExpr:
		for _, typeExpr := range typeExpr.Types {
			e := r.resolveTypeExpr(typeExpr)
			if err == nil {
				err = e
			}
		}
	case syntax.ListTypeExpr:
		err = r.resolveTypeExpr(typeExpr.ElementType)
	default:
		panic("Not implemented type expression kind to resolve.")
	}

	return
}

func (r *resolver) resolveStmt(stmt syntax.Stmt) (err *resolvingError) {
	r.CurrentStmt = stmt

	switch stmt := stmt.(type) {
	case syntax.BlockStmt:
		r.beginScope()
		defer r.endScope()

		err = r.resolveAll(stmt.Stmts)
	case syntax.LetStmt:
		if stmt.Initializer == nil {
			r.definePatternVars(stmt.Pat)

			if stmt.Type != nil {
				err = r.resolveTypeExpr(stmt.Type)
			}
			break
		}

		// A function should be able to reference itself to achieve recursion,
		// so it is declared before resolving its body:
		switch expr := stmt.Initializer.(type) {
		case syntax.FuncExpr:
			r.definePatternVars(stmt.Pat)
			err = r.resolveExpr(expr)
		default:
			err = r.resolveExpr(expr)
			r.definePatternVars(stmt.Pat)
		}

		if stmt.Type != nil {
			e := r.resolveTypeExpr(stmt.Type)
			if err == nil {
				err = e
			}
		}
	case syntax.AssignStmt:
		err = r.resolveExpr(stmt.RValue)

		switch expr := stmt.LValue.(type) {
		case syntax.VarExpr,
			syntax.TupleExpr,
			syntax.TupleIdxExpr,
			syntax.ListIdxExpr:
		default:
			r.reportErrorAt("Invalid assignment target.", expr.Location())
			err = &resolvingError{}
			return
		}

		e := r.resolveExpr(stmt.LValue)
		if err == nil {
			err = e
		}
	case syntax.ExprStmt:
		err = r.resolveExpr(stmt.Expr)
	case syntax.IfStmt:
		err = r.resolveExpr(stmt.Condition)

		r.beginScope()
		e := r.resolveAll(stmt.ThenBranch)
		r.endScope()

		if err == nil {
			err = e
		}

		if stmt.ElseBranch != nil {
			r.beginScope()
			e := r.resolveAll(stmt.ElseBranch)
			r.endScope()

			if err == nil {
				err = e
			}
		}
	case syntax.WhileStmt:
		wereInsideLoop := r.InsideLoop
		r.InsideLoop = true

		defer func() {
			r.InsideLoop = wereInsideLoop
		}()

		err = r.resolveExpr(stmt.Condition)
		e := r.resolveAll(stmt.Block)

		if err == nil {
			err = e
		}
	case syntax.ForNumStmt:
		wereInsideLoop := r.InsideLoop
		r.InsideLoop = true

		defer func() {
			r.InsideLoop = wereInsideLoop
		}()

		r.beginScope()
		defer r.endScope()

		err = r.resolveExpr(stmt.Start)

		e := r.resolveExpr(stmt.Limit)
		if err == nil {
			err = e
		}

		e = r.resolveExpr(stmt.Step)
		if err == nil {
			err = e
		}

		r.definePatternVars(stmt.Pat)

		r.beginScope()
		defer r.endScope()
		e = r.resolveAll(stmt.Block)
		if err == nil {
			err = e
		}
	case syntax.ForListStmt:
		wereInsideLoop := r.InsideLoop
		r.InsideLoop = true

		defer func() {
			r.InsideLoop = wereInsideLoop
		}()

		r.beginScope()
		defer r.endScope()

		err = r.resolveExpr(stmt.List)

		r.definePatternVars(stmt.IndexPat)
		r.definePatternVars(stmt.ValuePat)

		r.beginScope()
		defer r.endScope()
		e := r.resolveAll(stmt.Block)
		if err == nil {
			err = e
		}
	case syntax.ReturnStmt:
		if r.EnclosingFunc == nil {
			r.reportErrorAt("Can't return outside a function.", stmt.Location())
			err = &resolvingError{}
			return
		}

		if stmt.Value != nil {
			err = r.resolveExpr(stmt.Value)
			if err != nil {
				return
			}
		}

		if r.EnclosingFunc.Returns && stmt.Value == nil {
			r.reportErrorAt(
				"Some value should be specified in function that returns.",
				stmt.Location(),
			)
			err = &resolvingError{}
			return
		}

		if !r.EnclosingFunc.Returns && stmt.Value != nil {
			r.reportErrorAt(
				"No value should be specified in function that doesn't return.",
				stmt.Value.Location(),
			)
			err = &resolvingError{}
			return
		}
	case syntax.BreakStmt:
		if !r.InsideLoop {
			r.reportErrorAt("Can't break outside a loop.", stmt.Location())
			err = &resolvingError{}
			return
		}
	case syntax.ContinueStmt:
		if !r.InsideLoop {
			r.reportErrorAt("Can't continue outside a loop.", stmt.Location())
			err = &resolvingError{}
			return
		}
	case syntax.TypeStmt:
		r.resolveTypeExpr(stmt.Value)
		r.defineType(stmt.Name.Lexeme)
	default:
		panic("Not implemented statement kind to resolve.")
	}

	return
}

func (r *resolver) resolveAll(stmts []syntax.Stmt) (err *resolvingError) {
	for _, stmt := range stmts {
		e := r.resolveStmt(stmt)

		if e != nil {
			err = e
		}
	}

	return
}

func Resolve(
	source string, stmts []syntax.Stmt, badStmts map[syntax.StmtID]struct{},
) (
	map[int]int,
	map[syntax.TypeExprID]int,
	bool,
	[]diagnostics.Diagnostic,
) {
	r := resolver{
		Source:   source,
		Scopes:   scopes,
		BadStmts: badStmts,
		Vars:     vars,
		Types:    typs,
	}

	for name := range types.NativeTypes {
		r.defineType(name)
	}

	for _, function := range native.Functions {
		r.defineVar(function.Name)
	}

	_ = r.resolveAll(stmts)
	return r.Vars, r.Types, r.HadError, r.Diagnostics
}
