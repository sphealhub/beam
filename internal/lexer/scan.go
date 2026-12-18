package lexer

import "beam/internal/token"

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
