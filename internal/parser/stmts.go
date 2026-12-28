package parser

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/syntax"
)

// NOTE: ***********************************************************************
// The notation used to define the grammar rules is documented in
// 'parser.go' in this package.
// *****************************************************************************

// exprStmt ::= expr .
func (p *parser) exprStmt() (stmt syntax.Stmt, err *parsingError) {
	var expr syntax.Expr
	expr, err = p.expr()
	if err != nil {
		return
	}

	stmt = syntax.NewExprStmt(expr)
	return
}

// blockStmt ::= "{" { declStmt ";" } "}" .
//
// Do note the "{" should be consumed by the calling function.
func (p *parser) blockStmt() (stmts []syntax.Stmt, err *parsingError) {
	for !p.check(syntax.TokenBraceR) && !p.atEnd() {
		pos := p.Pos
		var errInDecl *parsingError
		decl, errInDecl := p.declaration()

		if errInDecl != nil {
			err = &parsingError{}

			// Ensures the parser moved forward
			if pos == p.Pos {
				p.advance()
			}
			continue
		}

		stmts = append(stmts, decl)

		if p.expect(syntax.TokenSemicolon) == nil {
			err = &parsingError{}
			continue
		}
	}

	if p.expect(syntax.TokenBraceR) == nil {
		err = &parsingError{}
		return
	}

	return
}

// ifStmt ::= "if" expr blockStmt { "elif" expr blockStmt } [ "else" blockStmt ] .
func (p *parser) ifStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	var cond syntax.Expr
	cond, err = p.expr()
	if err != nil {
		return
	}

	if p.expect(syntax.TokenBraceL) == nil {
		err = &parsingError{}
		return
	}

	var thenBranch []syntax.Stmt
	thenBranch, err = p.blockStmt()
	if err != nil {
		return
	}

	var elseBranch []syntax.Stmt = nil

	if p.match(syntax.TokenElif) {
		var elif syntax.Stmt
		elif, err = p.ifStmt()
		if err != nil {
			return
		}

		stmt = syntax.NewIfStmt(cond, thenBranch, []syntax.Stmt{elif}, loc)
		return
	}

	if p.match(syntax.TokenElse) {
		if p.expect(syntax.TokenBraceL) == nil {
			err = &parsingError{}
			return
		}

		elseBranch, err = p.blockStmt()
		if err != nil {
			return
		}
	}

	stmt = syntax.NewIfStmt(cond, thenBranch, elseBranch, loc)
	return
}

// whileStmt ::= "while" expr blockStmt .
func (p *parser) whileStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	var cond syntax.Expr
	cond, err = p.expr()
	if err != nil {
		return
	}

	if p.expect(syntax.TokenBraceL) == nil {
		err = &parsingError{}
		return
	}

	var block []syntax.Stmt
	block, err = p.blockStmt()
	if err != nil {
		return
	}

	stmt = syntax.NewWhileStmt(cond, block, loc)
	return
}

// forStmt ::= forNumStmt | forListStmt .
//
// forNumStmt ::= "for" pattern "=" expr "," expr [ "," expr ] blockStmt .
// forListStmt ::= "for" pattern "," pattern "in" expr blockStmt .
func (p *parser) forStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	patternFirstToken := p.peek()

	var pat syntax.Pattern
	pat, err = p.pattern()
	if err != nil {
		return
	}

	if p.match(syntax.TokenComma) {
		idxPat := pat

		var valuePat syntax.Pattern
		valuePat, err = p.pattern()
		if err != nil {
			return
		}

		if p.expect(syntax.TokenIn) == nil {
			err = &parsingError{}
			return
		}

		var list syntax.Expr
		list, err = p.expr()
		if err != nil {
			return
		}

		if p.expect(syntax.TokenBraceL) == nil {
			err = &parsingError{}
			return
		}

		var block []syntax.Stmt
		block, err = p.blockStmt()
		if err != nil {
			return
		}

		stmt = syntax.NewForListStmt(idxPat, valuePat, list, block, loc)
		return
	}

	if _, ok := pat.(syntax.TuplePattern); ok {
		p.reportErrorAt(
			patternFirstToken,
			"Expected variable name, but got tuple unpacking.",
		)
		err = &parsingError{}
		return
	}

	got := p.peek()
	if !p.expectWithMsg(
		syntax.TokenEqual,
		fmt.Sprintf("Expected '=' (or ',' for iteration), got '%s'.", got.Lexeme),
	) {
		err = &parsingError{}
		return
	}

	var start syntax.Expr
	start, err = p.expr()
	if err != nil {
		return
	}

	if !p.expectWithMsg(syntax.TokenComma, "Expected limit value.") {
		err = &parsingError{}
		return
	}

	var limit syntax.Expr
	limit, err = p.expr()
	if err != nil {
		return
	}

	var step syntax.Expr = syntax.MakeNumberLiteral(float64(1), loc)

	if p.match(syntax.TokenComma) {
		step, err = p.expr()
		if err != nil {
			return
		}
	}

	if p.expect(syntax.TokenBraceL) == nil {
		err = &parsingError{}
		return
	}

	var block []syntax.Stmt
	block, err = p.blockStmt()
	if err != nil {
		return
	}

	stmt = syntax.NewForNumStmt(pat, start, limit, step, block, loc)
	return
}

// repeatStmt ::= "repeat" blockStmt [ "until" expr ] .
func (p *parser) repeatStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	if p.expect(syntax.TokenBraceL) == nil {
		err = &parsingError{}
		return
	}

	var block []syntax.Stmt
	block, err = p.blockStmt()
	if err != nil {
		return
	}

	var cond syntax.Expr = syntax.MakeBooleanLiteral(false, loc)

	if p.match(syntax.TokenUntil) {
		cond, err = p.expr()
		if err != nil {
			return
		}
	}

	block = append(
		block, syntax.NewIfStmt(
			cond,
			[]syntax.Stmt{syntax.NewBreakStmt(loc)},
			nil,
			loc,
		),
	)

	stmt = syntax.NewWhileStmt(
		syntax.MakeBooleanLiteral(true, loc),
		block,
		loc,
	)
	return
}

// returnStmt ::= "return" [ expr ] .
func (p *parser) returnStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	if p.check(syntax.TokenSemicolon) {
		stmt = syntax.NewReturnStmtAt(nil, loc)
		return
	}

	var value syntax.Expr
	value, err = p.expr()
	if err != nil {
		return
	}

	stmt = syntax.NewReturnStmtAt(value, loc)
	return
}

// breakStmt ::= "break" .
func (p *parser) breakStmt() (stmt syntax.Stmt, err *parsingError) {
	stmt = syntax.NewBreakStmt(p.prev().Location())
	return
}

// continueStmt ::= "continue" .
func (p *parser) continueStmt() (stmt syntax.Stmt, err *parsingError) {
	stmt = syntax.NewContinueStmt(p.prev().Location())
	return
}

// assignmentStmt ::= ( expr "=" expr ) | exprStmt .
func (p *parser) assignmentStmt() (stmt syntax.Stmt, err *parsingError) {
	var expr syntax.Expr
	expr, err = p.expr()
	if err != nil {
		return
	}

	if p.match(syntax.TokenEqual) {
		var value syntax.Expr
		value, err = p.expr()
		if err != nil {
			return
		}

		stmt = syntax.NewAssignStmt(expr, value)
		return
	}

	stmt = syntax.NewExprStmt(expr)
	return
}

// stmt ::= blockStmt | ifStmt | whileStmt | forStmt | repeatStmt
// | returnStmt | breakStmt | continueStmt | exprStmt .
func (p *parser) stmt() (stmt syntax.Stmt, err *parsingError) {
	switch {
	case p.match(syntax.TokenBraceL):
		loc := p.prev().Location()

		var stmts []syntax.Stmt
		stmts, err = p.blockStmt()
		if err != nil {
			return
		}

		stmt = syntax.NewBlockStmt(stmts, loc)
	case p.match(syntax.TokenIf):
		return p.ifStmt()
	case p.match(syntax.TokenWhile):
		return p.whileStmt()
	case p.match(syntax.TokenFor):
		return p.forStmt()
	case p.match(syntax.TokenRepeat):
		return p.repeatStmt()
	case p.match(syntax.TokenReturn):
		return p.returnStmt()
	case p.match(syntax.TokenBreak):
		return p.breakStmt()
	case p.match(syntax.TokenContinue):
		return p.continueStmt()
	default:
		return p.assignmentStmt()
	}

	return
}
