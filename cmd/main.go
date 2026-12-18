package main

import (
	"beam/internal/lexer"
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("main.beam")

	if err != nil {
		panic(err)
	}

	tokens, err := lexer.New(string(data)).Tokenize()

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for _, tok := range tokens {
		fmt.Println(tok)
	}
}
