package parser

import "github.com/eduardo-lamounier/setly/internal/syntax"

// NOTE: ***********************************************************************
// The notation used to define the grammar rules is documented in
// 'parser.go' in this package.
// *****************************************************************************

// functionTypeExpr ::= "func" "(" paramsTypeList ")" [ "->" typeExpr ] .
//
// paramsTypeList ::= [ typeExpr { "," typeExpr } [ "," ] ] .
func (p *parser) functionTypeExpr() (typeExpr syntax.TypeExpr, err *parsingError) {
	loc := p.prev().Location()

	if p.expect(syntax.TokenParenL) == nil {
		err = &parsingError{}
		return
	}

	paramsType := []syntax.TypeExpr{}
	if !p.check(syntax.TokenParenR) {
		for {
			var paramType syntax.TypeExpr
			paramType, err = p.typeExpr()
			if err != nil {
				return
			}

			paramsType = append(paramsType, paramType)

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

	var returnType syntax.TypeExpr = nil
	if p.match(syntax.TokenArrowR) {
		returnType, err = p.typeExpr()
		if err != nil {
			return
		}
	}

	typeExpr = syntax.NewFuncTypeExpr(
		p.NextTypeExprID(),
		paramsType,
		returnType,
		loc,
	)
	return
}

// literalTypeExpr ::= functionTypeExpr
func (p *parser) literalTypeExpr() (typeExpr syntax.TypeExpr, err *parsingError) {
	switch {
	case p.match(syntax.TokenFunc):
		return p.functionTypeExpr()
	default:
		p.reportError("Expected a type.")
		err = &parsingError{}
		return
	}
}

// primaryTypeExpr ::= literalTypeExpr | namedTypeExpr .
//
// namedTypeExpr ::= ID | NIL .
func (p *parser) primaryTypeExpr() (typeExpr syntax.TypeExpr, err *parsingError) {
	switch {
	case p.match(syntax.TokenID, syntax.TokenNil):
		typeExpr = syntax.NewNamedTypeExpr(p.NextTypeExprID(), p.prev())
	default:
		return p.literalTypeExpr()
	}

	return
}

// unionTypeExpr ::= primaryTypeExpr { "|" primaryTypeExpr } .
func (p *parser) unionTypeExpr() (typeExpr syntax.TypeExpr, err *parsingError) {
	typeExpr, err = p.primaryTypeExpr()
	if err != nil {
		return
	}

	if p.check(syntax.TokenPipe) {
		types := []syntax.TypeExpr{typeExpr}

		for p.match(syntax.TokenPipe) {
			var type_ syntax.TypeExpr
			type_, err = p.primaryTypeExpr()
			if err != nil {
				return
			}

			types = append(types, type_)
		}

		typeExpr = syntax.NewUnionTypeExpr(p.NextTypeExprID(), types)
	}

	return
}

// typeExpr ::= unionTypeExpr .
func (p *parser) typeExpr() (syntax.TypeExpr, *parsingError) {
	return p.unionTypeExpr()
}

// paramsList ::= [ parameter { "," parameter } [ "," ] ] .
//
// parameter ::= ID ":" typeExpr .
func (p *parser) paramsList() (
	parameters []syntax.Parameter,
	err *parsingError,
) {
	if !p.check(syntax.TokenParenR) {
		for {
			var parameter syntax.Parameter
			if !p.expectWithMsg(syntax.TokenID, "Expected parameter name.") {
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

// primaryExpr ::= functionExpr | varExpr | literalExpr | groupingExpr .
//
// functionExpr ::= "func" "(" paramsList ")" [ "->" typeExpr ] blockStmt .
// varExpr      ::= ID .
// literalExpr  ::= "nil" | "false" | "true" | STRING | NUMBER .
// groupingExpr ::= "(" expr ")" .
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

		expr = syntax.NewFuncExpr(
			p.NextExprID(),
			nil,
			parameters,
			returnType,
			body,
			loc,
		)
		return
	}

	if p.match(syntax.TokenNil, syntax.TokenFalse, syntax.TokenTrue,
		syntax.TokenNumber, syntax.TokenString) {

		expr = syntax.NewLiteralExpr(p.NextExprID(), p.prev())
		return
	}

	if p.match(syntax.TokenParenL) {
		loc := p.prev().Location()

		expr, err = p.expr()
		if err != nil {
			return
		}

		if p.expect(syntax.TokenParenR) == nil {
			err = &parsingError{}
			return
		}

		expr = syntax.NewGroupingExpr(p.NextExprID(), expr, loc)
		return
	}

	if p.match(syntax.TokenID) {
		expr = syntax.NewVarExpr(p.NextExprID(), p.prev())
		return
	}

	p.reportError("Expected expression.")
	err = &parsingError{}
	return
}

// callExpr ::= primary { "(" argumentsList ")" } .
//
// argumentsList ::= [ expr { "," expr } [ "," ] ] .
func (p *parser) callExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.primaryExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenParenL) {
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

		expr = syntax.NewCallExpr(p.NextExprID(), expr, arguments)
	}

	return
}

// unaryExpr ::= callExpr | ( ( "-" | "+" ) unaryExpr ) .
func (p *parser) unaryExpr() (expr syntax.Expr, err *parsingError) {
	if p.match(syntax.TokenMinus, syntax.TokenPlus) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.unaryExpr()
		if err != nil {
			return
		}

		expr = syntax.NewUnaryExpr(
			p.NextExprID(),
			operator,
			right,
			operator.Location(),
		)
		return
	}

	return p.callExpr()
}

// factorExpr ::= unaryExpr { ( "*" | "/" ) unaryExpr } .
func (p *parser) factorExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.unaryExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenStar, syntax.TokenSlash) {
		operator := p.prev()

		var right syntax.Expr
		right, err = p.unaryExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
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

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
	}

	return
}

// comparisonExpr ::= termExpr { ( ">" | "<" | ">=" | "<=" ) termExpr } .
func (p *parser) comparisonExpr() (expr syntax.Expr, err *parsingError) {
	expr, err = p.termExpr()
	if err != nil {
		return
	}

	for p.match(syntax.TokenGreater, syntax.TokenLess,
		syntax.TokenGreaterEqual, syntax.TokenLessEqual) {

		operator := p.prev()

		var right syntax.Expr
		right, err = p.termExpr()
		if err != nil {
			return
		}

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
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

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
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

		expr = syntax.NewUnaryExpr(
			p.NextExprID(),
			operator,
			expr,
			operator.Location(),
		)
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

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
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

		expr = syntax.NewBinaryExpr(
			p.NextExprID(),
			operator,
			expr,
			right,
			expr.Location(),
		)
	}

	return
}

// expr ::= logicalOrExpr .
func (p *parser) expr() (expr syntax.Expr, err *parsingError) {
	return p.logicalOrExpr()
}
