package lexer

import (
	"beam/internal/token"
	"beam/pkg/types"
	"fmt"
	"unicode"
)

type Lexer struct {
	source types.Peekable[rune]
	column int
	line   int
}

func New(input string) *Lexer {
	return &Lexer{
		source: *types.Pable([]rune(input)),
		column: 1,
		line:   1,
	}
}

func (l *Lexer) pair(second rune, single token.Kind, double token.Kind) token.Token {
	if next, ok := l.source.Peek(); ok && next == second {
		l.source.Next()
		return token.Empty(double)
	}

	return token.Empty(single)
}

func (l *Lexer) double(char rune, kind token.Kind) token.Token {
	if next, ok := l.source.Peek(); ok && next == char {
		l.source.Next()
		return token.Empty(kind)
	}

	return token.New(token.Invalid, string(char))
}

func (l *Lexer) Tokenize() ([]token.Token, error) {
	var tokens []token.Token

	for !l.source.AtEnd() {
		char, ok := l.source.Peek()

		if !ok {
			break
		}

		var tok token.Token

		switch {
		case unicode.IsSpace(char):
			l.source.Next()
			continue
		case char == '#':
			l.skipComment()
			continue
		case isLetter(char) || char == '_':
			tok = l.scanIndet()
		case isDigit(char):
			tok = l.scanNumber()
		case char == '"':
			tok = l.scanString()
		default:
			tok = l.scanSymbol()
		}

		if tok.Kind == token.Invalid {
			return nil, fmt.Errorf("invalid token %q", tok.Value)
		}

		tokens = append(tokens, tok)
	}

	tokens = append(tokens, token.Empty(token.Eof))
	return tokens, nil
}
