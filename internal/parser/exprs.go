package parser

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/syntax"
)

// NOTE: ***********************************************************************
// The notation used to define the grammar rules is documented in
// 'parser.go' in this package.
// *****************************************************************************

// paramsList ::= [ parameter { "," parameter } [ "," ] ] .
//
// parameter ::= IDENT ":" typeExpr .
func (p *parser) paramsList() (
	parameters []syntax.Parameter,
	err *parsingError,
) {
	if !p.check(syntax.TokenParenR) {
		for {
			var parameter syntax.Parameter
			if !p.expectWithMsg(syntax.TokenIdent, "Expected parameter name.") {
				err = &parsingError{}
				return
			}

			parameter.Name = p.prev()

			if p.expect(syntax.TokenColon) == nil {
				err = &parsingError{}
				return
			}

			parameter.Type, err = p.typeExpr()
			if err != nil {
				return
			}

			parameters = append(parameters, parameter)

			// A comma after the last parameter is optional:
			if !p.match(syntax.TokenComma) || p.check(syntax.TokenParenR) {
				break
			}
		}
	}

	return
}

// primaryExpr ::= functionExpr
// | listExpr
// | varExpr
// | literalExpr
// | groupingExpr
// | tupleExpr .
//
// functionExpr ::= "func" "(" paramsList ")" [ "->" typeExpr ] blockStmt .
// listExpr     ::= "[" [ expr { "," expr } [ "," ] ] "]"
// varExpr      ::= IDENT .
// literalExpr  ::= "nil" | "false" | "true" | STRING | NUMBER .
// groupingExpr ::= "(" expr ")" .
// tupleExpr    ::= "(" expr "," [ expr { "," expr } [ "," ] ] ")" .
func (p *parser) primaryExpr() (expr syntax.Expr, err *parsingError) {
	if p.match(syntax.TokenFunc) {
		loc := p.prev().Location()

		if p.expect(syntax.TokenParenL) == nil {
			err = &parsingError{}
			return
		}

		var parameters []syntax.Parameter
		parameters, err = p.paramsList()
		if err != nil {
			return
		}

		if p.expect(syntax.TokenParenR) == nil {
			err = &parsingError{}
		}

		var returnType syntax.TypeExpr = nil

		if p.match(syntax.TokenArrowR) {
			returnType, err = p.typeExpr()
			if err != nil {
				return
			}
		}

		if !p.expectWithMsg(syntax.TokenBraceL, "Expected '{' before function body.") {
			err = &parsingError{}
			return
		}

		var body []syntax.Stmt
		body, err = p.blockStmt()
		if err != nil {
			return
		}

		expr = syntax.NewFuncExpr(nil, parameters, returnType, body, loc)
		return
	}

	if p.match(syntax.TokenBracketL) {
		loc := p.prev().Location()

		exprs := []syntax.Expr{}

		defer func() {
			expr = syntax.NewListExpr(exprs, loc)
		}()

		if p.match(syntax.TokenBracketR) {
			return
		}

		for {
			expr, err = p.expr()
			if err != nil {
				return
			}

			exprs = append(exprs, expr)

			if p.match(syntax.TokenBracketR) {
				break
			}

			if p.expect(syntax.TokenComma) == nil {
				err = &parsingError{}
				return
			}

			if p.match(syntax.TokenBracketR) {
				break
			}
		}
		return
	}

	if p.match(syntax.TokenNil, syntax.TokenFalse, syntax.TokenTrue,
		syntax.TokenNumber, syntax.TokenString) {

		expr = syntax.NewLiteralExpr(p.prev())
		return
	}

	if p.match(syntax.TokenParenL) {
		loc := p.prev().Location()

		expr, err = p.expr()
		if err != nil {
			return
		}

		// e.g. (10)
		if p.match(syntax.TokenParenR) {
			expr = syntax.NewGroupingExpr(expr, loc)
			return
		}

		if p.expect(syntax.TokenComma) == nil {
			err = &parsingError{}
			return
		}

		exprs := []syntax.Expr{expr}

		defer func() {
			expr = syntax.NewTupleExpr(exprs, loc)
		}()

		// e.g. (10,)
		if p.match(syntax.TokenParenR) {
			return
		}

		for {
			expr, err = p.expr()
			if err != nil {
				return
			}

			exprs = append(exprs, expr)

			// e.g. (10, 20)
			if p.match(syntax.TokenParenR) {
				break
			}

			if p.expect(syntax.TokenComma) == nil {
				err = &parsingError{}
				return
			}

			// e.g. (10, 20,)
			if p.match(syntax.TokenParenR) {
				break
			}
		}

		return
	}

	if p.match(syntax.TokenIdent) {
		expr = syntax.NewVarExpr(p.prev())
		return
	}

	p.reportError("Expected expression.")
	err = &parsingError{}
	return
}

// TUPLE_IDX ::= "(" NUMBER ")"
func (p *parser) tupleIdx() (idx syntax.Token, err *parsingError) {
	tok := p.expect(syntax.TokenNumber)

	if tok == nil {
		err = &parsingError{}
		return
	}

	if p.expect(syntax.TokenParenR) == nil {
		err = &parsingError{}
		return
	}

	idx = *tok
	return
}

// callExpr ::= primary
// {
// ( "(" argumentsList ")" )
// | ( ( "." TUPLE_IDX ) | ( "[" ( listIdx | listSlice ) "]" ) )
// } .
//
// listIdx       ::= expr
// listSlice     ::= [ expr ] ":" [ expr ]
// argumentsList ::= [ expr { "," expr } [ "," ] ] .
func (p *parser) callExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.primaryExpr()
	if err != nil {
		return
	}

	for {
		if p.match(syntax.TokenParenL) {
			arguments := []syntax.Expr{}
			if !p.check(syntax.TokenParenR) {
				for {
					var e syntax.Expr
					e, err = p.expr()
					if err != nil {
						return
					}

					arguments = append(arguments, e)

					// A comma after the last parameter is optional:
					if !p.match(syntax.TokenComma) || p.check(syntax.TokenParenR) {
						break
					}
				}
			}

			if p.expect(syntax.TokenParenR) == nil {
				err = &parsingError{}
				return
			}

			expr = syntax.NewCallExpr(expr, arguments)
		} else if p.match(syntax.TokenDot) {
			switch {
			case p.match(syntax.TokenParenL):
				var idx syntax.Token
				idx, err = p.tupleIdx()
				if err != nil {
					return
				}

				expr = syntax.NewTupleIdxExpr(expr, idx)
			default:
				p.reportError(
					fmt.Sprintf("Expected field after '.', got '%s'.", p.peek().Lexeme),
				)
				p.advance()
				err = &parsingError{}
				return
			}
		} else if p.match(syntax.TokenBracketL) {
			if p.match(syntax.TokenColon) {
				// [:]

				if p.match(syntax.TokenBracketR) {
					expr = syntax.NewListSliceExpr(expr, nil, nil)
					return
				}

				// [:expr]

				var right syntax.Expr
				right, err = p.expr()
				if err != nil {
					return
				}

				if p.expect(syntax.TokenBracketR) == nil {
					err = &parsingError{}
					return
				}

				expr = syntax.NewListSliceExpr(expr, nil, right)
				return
			}

			var idx syntax.Expr
			idx, err = p.expr()
			if err != nil {
				return
			}

			if p.match(syntax.TokenColon) {
				left := idx

				if p.match(syntax.TokenBracketR) {
					// [expr:]
					expr = syntax.NewListSliceExpr(expr, left, nil)
					return
				}

				// [expr:expr]

				var right syntax.Expr
				right, err = p.expr()
				if err != nil {
					return
				}

				expr = syntax.NewListSliceExpr(expr, left, right)
			} else {
				// [expr]
				expr = syntax.NewListIdxExpr(expr, idx)
			}

			if p.expect(syntax.TokenBracketR) == nil {
				err = &parsingError{}
				return
			}
		} else {
			break
		}
	}

	return
}

// typeAssertExpr ::= callExpr [ "::" typeExpr ] .
func (p *parser) typeAssertExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.callExpr()
	if err != nil {
		return
	}

	if p.match(syntax.TokenColonColon) {
		var typeExpr syntax.TypeExpr
		typeExpr, err = p.typeExpr()
		if err != nil {
			return
		}

		expr = syntax.NewTypeAssertExpr(expr, typeExpr)
	}

	return
}

// unaryExpr ::= typeAssertExpr | ( ( "-" | "+" ) unaryExpr ) .
func (p *parser) unaryExpr() (expr syntax.Expr, err *parsingError) {
	if p.match(syntax.TokenMinus, syntax.TokenPlus) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.unaryExpr()
		if err != nil {
			return
		}

		expr = syntax.NewUnaryExpr(operator, right, operator.Location())
		return
	}

	return p.typeAssertExpr()
}

// factorExpr ::= unaryExpr { ( "*" | "/" | "//" | "%" ) unaryExpr } .
func (p *parser) factorExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.unaryExpr()
	if err != nil {
		return
	}

	for p.match(
		syntax.TokenStar,
		syntax.TokenSlash,
		syntax.TokenSlashSlash,
		syntax.TokenPercent,
	) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.unaryExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// termExpr ::= factorExpr { ( "+" | "-" ) factorExpr } .
func (p *parser) termExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.factorExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenPlus, syntax.TokenMinus) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.factorExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// typeCheckExpr ::= termExpr [ "is" typeExpr ] .
func (p *parser) typeCheckExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.termExpr()
	if err != nil {
		return
	}

	if p.match(syntax.TokenIs) {
		var typ syntax.TypeExpr
		typ, err = p.typeExpr()
		if err != nil {
			return
		}

		expr = syntax.NewTypeCheckExpr(expr, typ)
	}

	return
}

// comparisonExpr ::= typeCheckExpr {
// ( ">" | "<" | ">=" | "<=" ) typeCheckExpr
// } .
func (p *parser) comparisonExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.typeCheckExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenGreater, syntax.TokenLess,
		syntax.TokenGreaterEqual, syntax.TokenLessEqual) {

		operator := p.prev()

		var right syntax.Expr
		right, err = p.typeCheckExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// equalityExpr ::= comparisonExpr { ( "~=" | "==" ) comparisonExpr } .
func (p *parser) equalityExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.comparisonExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenTildeEqual, syntax.TokenEqualEqual) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.comparisonExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// logicalNotExpr ::= equalityExpr | ( "not" logicalNotExpr ) .
func (p *parser) logicalNotExpr() (expr syntax.Expr, err *parsingError) {
	if p.match(syntax.TokenNot) {
		operator := p.prev()
		expr, err = p.logicalNotExpr()
		if err != nil {
			return
		}

		expr = syntax.NewUnaryExpr(operator, expr, operator.Location())
		return
	}

	return p.equalityExpr()
}

// logicalAndExpr ::= logicalNotExpr { "and" logicalNotExpr } .
func (p *parser) logicalAndExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.logicalNotExpr()

	if expr != nil {
		return
	}

	for p.match(syntax.TokenAnd) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.logicalNotExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// logicalOrExpr ::= logicalAndExpr { "or" logicalAndExpr } .
func (p *parser) logicalOrExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.logicalAndExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenOr) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.logicalAndExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(operator, expr, right, expr.Location())
	}

	return
}

// expr ::= logicalOrExpr .
func (p *parser) expr() (expr syntax.Expr, err *parsingError) {
	return p.logicalOrExpr()
}
