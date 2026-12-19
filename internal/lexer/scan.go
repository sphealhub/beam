package lexer

import (
	"beam/internal/token"
)

func (l *Lexer) scanIndet() token.Token {
	var value []rune

	for !l.source.AtEnd() {
		char, ok := l.source.Peek()

		if !ok || !isIndent(char) {
			break
		}

		consumed, _ := l.source.Next()
		value = append(value, consumed)
	}

	lexeme := string(value)

	if lexeme == "true" || lexeme == "false" {
		return token.New(token.Bool, lexeme)
	}

	kind := token.Lookup(lexeme)

	if kind != token.Ident {
		return token.Empty(kind)
	}

	return token.New(kind, lexeme)
}

func (l *Lexer) scanNumber() token.Token {
	var value []rune
	isFloat := false

	for !l.source.AtEnd() {
		char, ok := l.source.Peek()

		if !ok {
			break
		}

		if char == '.' && !isFloat {
			next, ok := l.source.PeekAt(1)

			if !ok || !isDigit(next) {
				break
			}

			isFloat = true
			consumed, _ := l.source.Next()
			value = append(value, consumed)
			continue
		}

		if !isDigit(char) {
			break
		}

		consumed, _ := l.source.Next()
		value = append(value, consumed)
	}

	if char, ok := l.source.Peek(); ok && (isLetter(char) || char == '_') {
		for !l.source.AtEnd() {
			char, ok := l.source.Peek()

			if !ok || !isIndent(char) {
				break
			}

			consumed, _ := l.source.Next()
			value = append(value, consumed)
		}

		return token.New(token.Invalid, string(value))
	}

	lexeme := string(value)

	if isFloat {
		return token.New(token.Float, lexeme)
	}

	return token.New(token.Int, lexeme)
}

func (l *Lexer) scanSymbol() token.Token {
	char, _ := l.source.Next()

	switch char {
	case '+':
		return l.pair('=', token.Plus, token.PlusAssign)
	case '*':
		return l.pair('=', token.Star, token.StarAssign)
	case '/':
		return l.pair('=', token.Slash, token.SlashAssign)
	case '%':
		return token.Empty(token.Percent)
	case '-':
		if next, ok := l.source.Peek(); ok && next == '>' {
			l.source.Next()
			return token.Empty(token.Arrow)
		}

		return l.pair('=', token.Minus, token.MinusAssign)
	case '=':
		return l.pair('=', token.Assign, token.Eq)
	case '!':
		return l.pair('=', token.Bang, token.Neq)
	case '<':
		return l.pair('=', token.Lt, token.Lte)
	case '>':
		return l.pair('=', token.Gt, token.Gte)
	case '&':
		return l.double('&', token.And)
	case '|':
		return l.double('|', token.Or)
	case '.':
		return l.pair('.', token.Dot, token.DotDot)
	case '(':
		return token.Empty(token.LParen)
	case ')':
		return token.Empty(token.RParen)
	case '{':
		return token.Empty(token.LBrace)
	case '}':
		return token.Empty(token.RBrace)
	case '[':
		return token.Empty(token.LBracket)
	case ']':
		return token.Empty(token.RBracket)
	case ',':
		return token.Empty(token.Comma)
	case ':':
		return token.Empty(token.Colon)
	case ';':
		return token.Empty(token.Semi)
	}

	return token.New(token.Invalid, string(char))
}

func (l *Lexer) scanString() token.Token {
	l.source.Next()
	var value []rune

	for !l.source.AtEnd() {
		char, ok := l.source.Peek()

		if !ok || char == '\n' {
			break
		}

		l.source.Next()

		if char == '"' {
			return token.New(token.String, string(value))
		}

		value = append(value, char)
	}

	return token.New(token.Invalid, string(value))
}

func (l *Lexer) skipComment() {
	for !l.source.AtEnd() {
		char, ok := l.source.Peek()

		if !ok || char == '\n' {
			return
		}

		l.source.Next()
	}
}

func isLetter(char rune) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func isDigit(char rune) bool {
	return char >= '0' && char <= '9'
}

func isIndent(char rune) bool {
	return isLetter(char) || isDigit(char) || char == '_'
}
