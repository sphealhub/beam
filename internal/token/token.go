package token

type Kind int

const (
	Invalid Kind = iota
	Ident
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

	operator_start
	Plus    // +
	Minus   // -
	Slash   // /
	Star    // *
	Percent // %

	Eq  // ==
	Neq // !=
	Lt  // <
	Gt  // >
	Lte // <=
	Gte // >=

	And  // &&
	Or   // ||
	Bang // !

	Assign      // =
	PlusAssign  // +=
	MinusAssign // -=
	StarAssign  // *=
	SlashAssign // /=
	operator_end

	LParen   // (
	RParen   // )
	LBrace   // {
	RBrace   // }
	LBracket // [
	RBracket // ]
	Comma    // ,
	Colon    // :
	Semi     // ;
	Dot      // .
	DotDot   // ..
	Arrow    // ->
)

var tokens = [...]string{
	Invalid: "invalid",
	Ident:   "ident",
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

	Eq:  "==",
	Neq: "!=",
	Lt:  "<",
	Gt:  ">",
	Lte: "<=",
	Gte: ">=",

	And:  "&&",
	Or:   "||",
	Bang: "!",

	Assign:      "=",
	PlusAssign:  "+=",
	MinusAssign: "-=",
	StarAssign:  "*=",
	SlashAssign: "/=",

	LParen:   "(",
	RParen:   ")",
	LBrace:   "{",
	RBrace:   "}",
	LBracket: "[",
	RBracket: "]",
	Comma:    ",",
	Colon:    ":",
	Semi:     ";",
	Dot:      ".",
	DotDot:   "..",
	Arrow:    "->",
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

func (tok *Token) IsOperator() bool {
	return tok.Kind > operator_start && tok.Kind < operator_end
}
