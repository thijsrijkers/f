package compiler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
)

type stageOutput struct {
	file  string
	write func(r *Result, w io.Writer) error
}

var stageOutputs = []stageOutput{
	{file: "tokens.txt", write: writeTokens},
}

func (r *Result) WriteOutput(dir string) error {
	for _, out := range stageOutputs {
		if err := writeFile(filepath.Join(dir, out.file), r, out.write); err != nil {
			return err
		}
	}

	return nil
}

func writeFile(path string, r *Result, write func(*Result, io.Writer) error) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return write(r, f)
}

func writeTokens(r *Result, w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, tok := range r.Tokens {
		pos := r.File.Position(tok.Pos)
		fmt.Fprintf(tw, "%d:%d\t%s\t%q\n", pos.Line, pos.Column, tok.Kind, tok.Text)
	}

	return tw.Flush()
}
