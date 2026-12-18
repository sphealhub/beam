package token

var keywords map[string]Kind

func init() {
	keywords = make(map[string]Kind, keyword_end-(keyword_start+1))

	for i := keyword_start + 1; i < keyword_end; i++ {
		keywords[tokens[i]] = i
	}
}

func Lookup(word string) Kind {
	if kind, ok := keywords[word]; ok {
		return kind
	}

	return Ident
}
