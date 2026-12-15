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

	lexer := lexer.New(string(data))
	fmt.Println(lexer.Tokenize())
}
