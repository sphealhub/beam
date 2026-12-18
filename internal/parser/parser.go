package parser

import (
	"beam/internal/token"
	"beam/pkg/types"
)

type Parser struct {
	tokens types.Peekable[token.Token]
}

func New(tokens []token.Token) *Parser {
	return &Parser{tokens: *types.Pable(tokens)}
}

func (p *Parser) match(types ...token.Kind) bool {
	if len(types) == 0 {
		return false
	}

	for i, kind := range types {
		tok, ok := p.tokens.PeekAt(i)

		if !ok || tok.Kind != kind {
			return false
		}
	}

	return true
}
