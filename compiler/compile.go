package compiler

import (
	"f/lexer"
	"f/token"
)

type Progress interface {
	Begin(stage string)
	End(stage string, failed bool)
}

type quiet struct{}

func (quiet) Begin(string)     {}
func (quiet) End(string, bool) {}

var Quiet Progress = quiet{}

type Result struct {
	File   *token.File
	Tokens []token.Token
}

func Compile(name string, text []byte, progress Progress) (*Result, Diagnostics) {
	file := token.NewFile(name)
	var diags Diagnostics

	report := func(pos token.Pos, msg string) {
		diags = append(diags, Diagnostic{Pos: file.Position(pos), Msg: msg})
	}

	progress.Begin("Lexing")
	tokens := lexer.All(file, text, report)
	progress.End("Lexing", len(diags) > 0)

	return &Result{File: file, Tokens: tokens}, diags
}
