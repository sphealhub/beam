package token

const (
	Ident int = iota
	Eof
)

type Token struct {
	Type  int
	Value string
}

func New(kind int, value string) Token {
	return Token{Type: kind, Value: value}
}

func Empty(kind int) Token {
	return Token{Type: kind}
}
