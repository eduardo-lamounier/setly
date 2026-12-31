// Package lexer Defines and implements functions for converting the
// source to a sequence of tokens
package lexer

import (
	"fmt"
	"slices"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/eduardo-lamounier/setly/internal/diagnostics"
	"github.com/eduardo-lamounier/setly/internal/syntax"
)

type lexer struct {
	Source string
	Pos    int
	Start  int
	Line   int
	Col    int

	HadError    bool
	Diagnostics []diagnostics.Diagnostic
	Tokens      []syntax.Token
}

func (l lexer) location() syntax.Location {
	return syntax.NewLocation(l.Pos, l.Line, l.Col)
}

func (l lexer) atEnd() bool {
	return l.Pos >= len(l.Source)
}

func (l *lexer) advanceBy(n int) {
	for range n {
		if l.atEnd() {
			return
		}

		r, size := utf8.DecodeRuneInString(l.Source[l.Pos:])

		if r == '\n' {
			l.Line++
			l.Col = 0
		} else {
			l.Col++
		}

		l.Pos += size
	}
}

func (l *lexer) advance() { l.advanceBy(1) }

func (l *lexer) finish() {
	l.Pos = len(l.Source)
}

func (l lexer) peekNext() rune {
	if l.Pos+1 >= len(l.Source) {
		return 0
	}

	r, _ := utf8.DecodeRuneInString(l.Source[l.Pos+1:])
	return r
}

func (l lexer) peek() rune {
	if l.atEnd() {
		return 0
	}

	r, _ := utf8.DecodeRuneInString(l.Source[l.Pos:])
	return r
}

func (l lexer) peekSub(n int) string {
	return l.Source[l.Pos:min(len(l.Source), l.Pos+n)]
}

func (l *lexer) match(expected ...rune) bool {
	if l.atEnd() {
		return false
	}

	r, _ := utf8.DecodeRuneInString(l.Source[l.Pos:])
	if !slices.Contains(expected, r) {
		return false
	}

	l.advance()
	return true
}

func (l *lexer) lexemeBegins() {
	l.Start = l.Pos
}

func (l *lexer) reportErrorAt(message string, pos int, line int, col int) {
	l.HadError = true
	l.Diagnostics = append(l.Diagnostics, diagnostics.New(
		diagnostics.Error, message, syntax.NewLocation(pos, line, col), l.Source,
	))
}

func (l *lexer) reportWarningAt(message string, pos int, line int, col int) {
	l.Diagnostics = append(l.Diagnostics, diagnostics.New(
		diagnostics.Warning, message, syntax.NewLocation(pos, line, col), l.Source,
	))
}

func (l *lexer) emitToken(kind syntax.TokenKind) {
	l.emitLiteralToken(kind, nil)
}

func (l *lexer) emitLiteralToken(
	kind syntax.TokenKind, literal any,
) {
	line := l.Line
	col := l.Col

	for i := l.Pos - 1; i > l.Start; i-- {
		if l.Source[i] == '\n' {
			line--
			col = 0
		} else {
			col--
		}
	}

	token := syntax.NewLiteralToken(
		kind, l.Source[l.Start:l.Pos], literal,
		syntax.NewLocation(l.Start, line, col),
	)

	l.Tokens = append(l.Tokens, token)
}

func (l *lexer) scanToken() {
	l.lexemeBegins()
	chr := l.peek()
	l.advance()

	switch chr {
	case '@':
		// Line comment:
		if !l.match('@') {
			for ; !l.atEnd(); l.advance() {
				if l.peek() == '\n' {
					l.lexemeBegins()
					l.advance()
					l.emitToken(syntax.TokenNewline)
					break
				}
			}
			break
		}

		line, col := l.Line, l.Col

		// Block comment:
		newline := false
		for ; !l.atEnd() && l.peekSub(2) != "@@"; l.advance() {
			if l.peek() == '\n' && !newline {
				newline = true
				l.lexemeBegins()
				l.advance()
				l.emitToken(syntax.TokenNewline)
			}
		}

		if l.atEnd() {
			l.reportErrorAt("Comment block wasn't closed.", l.Start, line, col)
			break
		}

		l.advanceBy(2) // Consumes the "@@"

	case '(':
		l.emitToken(syntax.TokenParenL)
	case ')':
		l.emitToken(syntax.TokenParenR)
	case '[':
		l.emitToken(syntax.TokenBracketL)
	case ']':
		l.emitToken(syntax.TokenBracketR)
	case '{':
		l.emitToken(syntax.TokenBraceL)
	case '}':
		l.emitToken(syntax.TokenBraceR)
	case ',':
		l.emitToken(syntax.TokenComma)
	case '.':
		l.emitToken(syntax.TokenDot)
	case '|':
		l.emitToken(syntax.TokenPipe)
	case ':':
		if l.match(':') {
			l.emitToken(syntax.TokenColonColon)
		} else {
			l.emitToken(syntax.TokenColon)
		}
	case ';':
		l.emitToken(syntax.TokenSemicolon)
	case '+':
		l.emitToken(syntax.TokenPlus)
	case '-':
		if l.match('>') {
			l.emitToken(syntax.TokenArrowR)
		} else {
			l.emitToken(syntax.TokenMinus)
		}
	case '*':
		l.emitToken(syntax.TokenStar)
	case '/':
		if l.match('/') {
			l.emitToken(syntax.TokenSlashSlash)
		} else {
			l.emitToken(syntax.TokenSlash)
		}
	case '%':
		l.emitToken(syntax.TokenPercent)
	case '=':
		if l.match('=') {
			l.emitToken(syntax.TokenEqualEqual)
		} else {
			l.emitToken(syntax.TokenEqual)
		}
	case '~':
		if l.match('=') {
			l.emitToken(syntax.TokenTildeEqual)
		} else {
			l.reportErrorAt("Unexpected character \"~\"", l.Pos-1, l.Line, l.Col-1)
		}
	case '<':
		if l.match('=') {
			l.emitToken(syntax.TokenLessEqual)
		} else {
			l.emitToken(syntax.TokenLess)
		}
	case '>':
		if l.match('=') {
			l.emitToken(syntax.TokenGreaterEqual)
		} else {
			l.emitToken(syntax.TokenGreater)
		}
	case ' ', '\r', '\t':
	case '\n':
		l.emitToken(syntax.TokenNewline)

	case '"': // String literal
		line, col := l.Line, l.Col

		for ; l.peek() != '"' && l.peek() != '\n' && !l.atEnd(); l.advance() {
		}

		if l.peek() == '\n' || l.atEnd() {
			l.reportErrorAt("Unterminated string.", l.Start, line, col)
			// Skips the following lines as too many
			// unreadable errors may occur:
			l.finish()
			break
		}

		l.advance() // Consumes the last "
		s := l.Source[l.Start+1 : l.Pos-1]
		l.emitLiteralToken(syntax.TokenString, s)

	default:
		// Number literal:
		if unicode.IsDigit(chr) {
			for ; unicode.IsDigit(l.peek()); l.advance() {
			}

			if l.peek() == '.' && unicode.IsDigit(l.peekNext()) {
				l.advance() // Consumes the .

				for ; unicode.IsDigit(l.peek()); l.advance() {
				}
			}

			n, err := strconv.ParseFloat(l.Source[l.Start:l.Pos], 64)
			if err != nil {
				panic("Could not convert number literal to a float.")
			}

			l.emitLiteralToken(syntax.TokenNumber, n)
			break
		}

		// Identifier:
		if unicode.IsLetter(chr) || chr == '_' {
			for ; unicode.IsLetter(l.peek()) || l.peek() == '_' || unicode.IsNumber(l.peek()); l.advance() {
			}

			for l.match('\'') {
			}

			s := l.Source[l.Start:l.Pos]
			if tk, isKeyword := syntax.KeywordForLexeme[s]; isKeyword {
				l.emitToken(tk)
			} else if s == "_" {
				l.emitToken(syntax.TokenUnderscore)
			} else {
				l.emitLiteralToken(syntax.TokenIdent, s)
			}

			break
		}

		l.reportErrorAt(
			fmt.Sprintf("Unexpected character \"%c\"", chr), l.Pos-1, l.Line, l.Col-1,
		)
	}
}

func (l *lexer) insertSemicolons() {
	endsStatement := func(tk syntax.TokenKind) bool {
		switch tk {
		case syntax.TokenParenR,
			syntax.TokenBracketR,
			syntax.TokenBraceR,
			syntax.TokenString,
			syntax.TokenNumber,
			syntax.TokenFalse,
			syntax.TokenTrue,
			syntax.TokenNil,
			syntax.TokenIdent,
			syntax.TokenReturn,
			syntax.TokenBreak,
			syntax.TokenContinue:
			return true
		default:
			return false
		}
	}

	for i, tok := range l.Tokens {
		if i == 0 || !endsStatement(l.Tokens[i-1].Kind) {
			continue
		}

		switch tok.Kind {
		case syntax.TokenNewline:
			l.Tokens[i].Kind = syntax.TokenSemicolon
			l.Tokens[i].Lexeme = ";"
		case syntax.TokenEOF:
			newTok := l.Tokens[i]
			newTok.Kind = syntax.TokenSemicolon
			newTok.Lexeme = ";"

			l.Tokens = slices.Insert(l.Tokens, i, newTok)
		}
	}
}

func Scan(source string) ([]syntax.Token, bool, []diagnostics.Diagnostic) {
	l := lexer{
		Source: source,
		Pos:    0,
		Start:  0,
		Line:   1,
		Col:    1,

		Diagnostics: []diagnostics.Diagnostic{},
		Tokens:      []syntax.Token{},
	}

	for ; !l.atEnd(); l.scanToken() {
	}

	l.lexemeBegins()
	l.emitToken(syntax.TokenEOF)

	l.insertSemicolons() // Replaces some newlines with semicolons

	return l.Tokens, l.HadError, l.Diagnostics
}
