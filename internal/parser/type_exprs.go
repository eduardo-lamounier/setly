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

	typeExpr = syntax.NewFuncTypeExpr(paramsType, returnType, loc)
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

// primaryTypeExpr ::= literalTypeExpr
// | namedTypeExpr
// | groupingTypeExpr
// | tupleTypeExpr
// | listTypeExpr .
//
// namedTypeExpr ::= IDENT | NIL .
// groupingTypeExpr ::= "(" typeExpr ")" .
// tupleTypeExpr ::=
// "(" typeExpr "," [ typeExpr { "," typeExpr } [ "," ] ] ")" .
// listTypeExpr ::= "[ expr "]
func (p *parser) primaryTypeExpr() (typeExpr syntax.TypeExpr, err *parsingError) {
	switch {
	case p.match(syntax.TokenIdent, syntax.TokenNil):
		typeExpr = syntax.NewNamedTypeExpr(p.prev())
	case p.match(syntax.TokenParenL):
		loc := p.prev().Location()

		typeExpr, err = p.typeExpr()
		if err != nil {
			return
		}

		// e.g. (number)
		if p.match(syntax.TokenParenR) {
			typeExpr = syntax.NewGroupingTypeExpr(typeExpr, loc)
			return
		}

		if p.expect(syntax.TokenComma) == nil {
			err = &parsingError{}
			return
		}

		types := []syntax.TypeExpr{typeExpr}

		defer func() {
			typeExpr = syntax.NewTupleTypeExpr(types, loc)
		}()

		// e.g. (number,)
		if p.match(syntax.TokenParenR) {
			return
		}

		for {
			typeExpr, err = p.typeExpr()
			if err != nil {
				return
			}

			types = append(types, typeExpr)

			// e.g. (number, string)
			if p.match(syntax.TokenParenR) {
				break
			}

			if p.expect(syntax.TokenComma) == nil {
				err = &parsingError{}
				return
			}

			// e.g. (number, string,)
			if p.match(syntax.TokenParenR) {
				break
			}
		}
	case p.match(syntax.TokenBracketL):
		loc := p.prev().Location()

		typeExpr, err = p.typeExpr()

		if p.expect(syntax.TokenBracketR) == nil {
			err = &parsingError{}
			return
		}

		typeExpr = syntax.NewListTypeExpr(typeExpr, loc)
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

		typeExpr = syntax.NewUnionTypeExpr(types)
	}

	return
}

// typeExpr ::= unionTypeExpr .
func (p *parser) typeExpr() (syntax.TypeExpr, *parsingError) {
	return p.unionTypeExpr()
}
