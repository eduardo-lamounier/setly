package parser

import (
	"slices"

	"github.com/eduardo-lamounier/setly/internal/syntax"
)

// NOTE: ***********************************************************************
// The notation used to define the grammar rules is documented in
// 'parser.go' in this package.
// *****************************************************************************

// printStmt ::= "print" "(" [ expr ] ")" .
func (p *parser) printStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	if p.expect(syntax.TokenParenL) == nil {
		err = &parsingError{}
		return
	}

	if p.match(syntax.TokenParenR) {
		stmt = syntax.NewPrintStmt(p.NextStmtID(), nil, loc)
		return
	}

	var expr syntax.Expr
	expr, err = p.expr()
	if err != nil {
		return
	}

	if p.expect(syntax.TokenParenR) == nil {
		err = &parsingError{}
		return
	}

	stmt = syntax.NewPrintStmt(p.NextStmtID(), expr, loc)
	return
}

// exprStmt ::= expr .
func (p *parser) exprStmt() (stmt syntax.Stmt, err *parsingError) {
	var expr syntax.Expr
	expr, err = p.expr()
	if err != nil {
		return
	}

	stmt = syntax.NewExprStmt(p.NextStmtID(), expr)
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

		stmt = syntax.NewIfStmt(p.NextStmtID(), cond, thenBranch, []syntax.Stmt{elif}, loc)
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

	stmt = syntax.NewIfStmt(p.NextStmtID(), cond, thenBranch, elseBranch, loc)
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

	stmt = syntax.NewWhileStmt(p.NextStmtID(), cond, block, loc)
	return
}

// forNumStmt ::= "for" ID "=" expr "," expr [ "," expr ] blockStmt .
func (p *parser) forStmt() (stmt syntax.Stmt, err *parsingError) {
	loc := p.prev().Location()

	if !p.expectWithMsg(syntax.TokenID, "Expected variable name.") {
		err = &parsingError{}
		return
	}

	varName := p.prev()

	if p.expect(syntax.TokenEqual) == nil {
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

	stmt = syntax.NewForNumStmt(
		p.NextStmtID(),
		varName,
		start, limit, step,
		block,
		loc,
	)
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
			p.NextStmtID(),
			cond,
			[]syntax.Stmt{syntax.NewBreakStmt(p.NextStmtID(), loc)},
			nil,
			loc,
		),
	)

	stmt = syntax.NewWhileStmt(
		p.NextStmtID(),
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
		stmt = syntax.NewReturnStmtAt(p.NextStmtID(), nil, loc)
		return
	}

	var value syntax.Expr
	value, err = p.expr()
	if err != nil {
		return
	}

	stmt = syntax.NewReturnStmtAt(p.NextStmtID(), value, loc)
	return
}

// breakStmt ::= "break" .
func (p *parser) breakStmt() (stmt syntax.Stmt, err *parsingError) {
	stmt = syntax.NewBreakStmt(p.NextStmtID(), p.prev().Location())
	return
}

// continueStmt ::= "continue" .
func (p *parser) continueStmt() (stmt syntax.Stmt, err *parsingError) {
	stmt = syntax.NewContinueStmt(p.NextStmtID(), p.prev().Location())
	return
}

// assignmentStmt ::= ID "=" { ID "=" } expr
func (p *parser) assignmentStmt() (stmt syntax.Stmt, err *parsingError) {
	name := p.peek()
	p.advance()

	p.advance() // Consumes the '='

	loc := name.Location()
	var stmts []syntax.Stmt

	currentName := name

	for p.check(syntax.TokenID) && p.checkNext(syntax.TokenEqual) {
		stmts = append(
			stmts,
			syntax.NewAssignStmt(
				p.NextStmtID(),
				currentName,
				syntax.NewVarExpr(p.NextExprID(), p.peek()),
			),
		)
		currentName = p.peek()

		p.advance()
		p.advance() // The '='
	}

	var value syntax.Expr
	value, err = p.expr()
	if err != nil {
		return
	}

	stmts = append(
		stmts,
		syntax.NewAssignStmt(p.NextStmtID(), currentName, value),
	)

	// If there is:
	//   a = b = 10
	// 'b' should be assigned to 10 before 'a' is assigned to 'b',
	// so we reverse 'stmts' to get the assignments from right to left:
	slices.Reverse(stmts)

	stmt = syntax.NewBlockStmt(p.NextStmtID(), stmts, loc)
	return
}

// stmt ::= printStmt | blockStmt | ifStmt | whileStmt | forNumStmt | repeatStmt
// | returnStmt | breakStmt | continueStmt | exprStmt .
func (p *parser) stmt() (stmt syntax.Stmt, err *parsingError) {
	switch {
	case p.match(syntax.TokenPrint):
		return p.printStmt()
	case p.match(syntax.TokenBraceL):
		loc := p.prev().Location()

		var stmts []syntax.Stmt
		stmts, err = p.blockStmt()
		if err != nil {
			return
		}

		stmt = syntax.NewBlockStmt(p.NextStmtID(), stmts, loc)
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
	case p.check(syntax.TokenID) && p.checkNext(syntax.TokenEqual):
		return p.assignmentStmt()
	default:
		return p.exprStmt()
	}

	return
}
