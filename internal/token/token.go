package token

type Kind int

const (
	Ident Kind = iota
	Comment
	Eof

	literal_start
	String
	Char
	Bool
	Int
	Float
	literal_end

	keyword_start
	Fun
	If
	Else
	When
	For
	Break
	Continue
	Return
	In
	Import
	keyword_end

	Plus    // +
	Minus   // -
	Slash   // /
	Star    // *
	Percent // %
)

var tokens = [...]string{
	Ident:   "ident",
	Comment: "comment",
	Eof:     "eof",

	String: "string",
	Char:   "char",
	Bool:   "bool",
	Int:    "int",
	Float:  "float",

	Fun:      "fun",
	If:       "if",
	Else:     "else",
	When:     "when",
	For:      "for",
	Break:    "break",
	Continue: "continue",
	Return:   "return",
	In:       "in",
	Import:   "import",

	Plus:    "+",
	Minus:   "-",
	Slash:   "/",
	Star:    "*",
	Percent: "%",
}

type Token struct {
	Kind  Kind
	Value string
}

func New(kind Kind, value string) Token {
	return Token{Kind: kind, Value: value}
}

func Empty(kind Kind) Token {
	return Token{Kind: kind}
}

func (tok *Token) IsLiteral() bool {
	return tok.Kind > literal_start && tok.Kind < literal_end
}

func (tok *Token) IsKeyword() bool {
	return tok.Kind > keyword_start && tok.Kind < keyword_end
}
