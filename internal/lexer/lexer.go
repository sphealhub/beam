package lexer

import (
	"beam/internal/token"
	"beam/pkg/types"
	"fmt"
	"os"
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

func IsIndent(char rune) bool {
	return unicode.IsLetter(char) || unicode.IsDigit(char) || char == '_'
}

func (lex *Lexer) Tokenize() []token.Token {
	var tokens []token.Token

	for !lex.source.AtEnd() {
		char, ok := lex.source.Peek()

		if !ok {
			break
		}

		if char > unicode.MaxASCII {
			fmt.Printf("Invalid character %c\n", char)
			os.Exit(1)
		}

		switch {
		case unicode.IsSpace(char):
			lex.source.Next()
		case IsIndent(char):
			tokens = append(tokens, lex.ScanIndet())
		default:
			fmt.Printf("Unknown character %c\n", char)
			os.Exit(1)
		}
	}

	tokens = append(tokens, token.Empty(token.Eof))
	return tokens
}
