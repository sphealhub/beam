package lexer

import (
	"beam/internal/token"
	"unicode"
)

func (lex *Lexer) ScanIndet() token.Token {
	var value []rune

	for !lex.source.AtEnd() {
		char, ok := lex.source.Peek()

		if !ok || !IsIndent(char) {
			break
		}

		consumed, _ := lex.source.Next()
		value = append(value, consumed)
	}

	lexeme := string(value)
	kind := token.Lookup(lexeme)

	if kind != token.Ident {
		return token.Empty(kind)
	}

	return token.New(kind, lexeme)
}

func (lex *Lexer) ScanNumber() token.Token {
	var value []rune
	isFloat := false

	for !lex.source.AtEnd() {
		char, ok := lex.source.Peek()

		if !ok {
			break
		}

		if char == '.' && !isFloat {
			next, ok := lex.source.PeekAt(1)

			if !ok || !unicode.IsDigit(next) {
				break
			}

			isFloat = true
			consumed, _ := lex.source.Next()
			value = append(value, consumed)
			continue
		}

		if !unicode.IsDigit(char) {
			break
		}

		consumed, _ := lex.source.Next()
		value = append(value, consumed)
	}

	lexeme := string(value)

	if isFloat {
		return token.New(token.Float, lexeme)
	}

	return token.New(token.Int, lexeme)
}

func IsIndent(char rune) bool {
	return unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_'
}
