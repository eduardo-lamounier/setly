package parser

import (
	"fmt"

	"github.com/eduardo-lamounier/setly/internal/syntax"
)

// NOTE: ***********************************************************************
// The notation used to define the grammar rules is documented in
// 'parser.go' in this package.
// *****************************************************************************

// pattern ::= idPattern | tuplePattern .
//
// idPattern    ::= IDENT .
// tuplePattern ::= "(" IDENT "," [ IDENT { "," IDENT } [ "," ] ] ")"
func (p *parser) pattern() (pat syntax.Pattern, err *parsingError) {
	loc := p.peek().Location()

	switch {
	case p.match(syntax.TokenUnderscore):
		underscore := p.prev()
		pat = syntax.NewWildPattern(underscore.Location())
	case p.match(syntax.TokenIdent):
		name := p.prev()
		pat = syntax.NewIdentPattern(name)
	case p.match(syntax.TokenParenL):
		var pats []syntax.Pattern

		pat, err = p.pattern()
		if err != nil {
			return
		}

		if p.expect(syntax.TokenComma) == nil {
			err = &parsingError{}
			return
		}

		pats = []syntax.Pattern{pat}

		defer func() {
			pat = syntax.NewTuplePattern(pats, loc)
		}()

		// e.g. (a, )
		if p.match(syntax.TokenParenR) {
			return
		}

		for {
			pat, err = p.pattern()
			if err != nil {
				return
			}

			pats = append(pats, pat)

			// e.g. (a, b)
			if p.match(syntax.TokenParenR) {
				break
			}

			if p.expect(syntax.TokenComma) == nil {
				err = &parsingError{}
			}

			// e.g. (a, b,)
			if p.match(syntax.TokenParenR) {
				break
			}
		}
	default:
		p.reportError(
			fmt.Sprintf(
				"Expected variable name or tuple unpacking, got '%s'.", p.peek().Lexeme,
			),
		)
		err = &parsingError{}
	}

	return
}
