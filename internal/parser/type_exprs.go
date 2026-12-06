package parser

import "github.com/eduardo-lamounier/setly/internal/syntax"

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
