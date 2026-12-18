package main

import (
	"fmt"
	"os"

	"github.com/NesANTIME/ychlang/lexer"
	"github.com/NesANTIME/ychlang/parser"
)

func ReadRecipe(pathfile string) error {
	source, err := os.ReadFile(pathfile)
	if err != nil {
		return fmt.Errorf("[Error] read recipe file: %v", err)
	}

	l := lexer.New(string(source))
	p, err := parser.New(l)
	if err != nil {
		return fmt.Errorf("[Error] %v", err)
	}

	recipe, err := p.Parse()
	if err != nil {
		return fmt.Errorf("[Error] %v", err)
	}

	fmt.Printf("%+v\n", recipe)

	return nil
}
