package main

import (
	"errors"
	"flag"
	"io"
	"os"

	"f/compiler"
	"f/tui"
)

const buildUsage = "usage: f build [--output] <file.f>"

func build(args []string) error {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	output := flags.Bool("output", false, "write the compiler output to a temp folder")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() != 1 {
		return errors.New(buildUsage)
	}
	path := flags.Arg(0)

	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	res, diags := compiler.Compile(path, text, &spinnerProgress{file: path})

	if *output {
		if err := writeOutput(res); err != nil {
			return err
		}
	}

	if len(diags) > 0 {
		return diags
	}

	return nil
}

func writeOutput(res *compiler.Result) error {
	spinner := tui.Start("Writing output")
	dir, err := os.MkdirTemp("", "f-build-")

	if err == nil {
		err = res.WriteOutput(dir)
	}

	if err != nil {
		spinner.Fail("Writing output")
		return err
	}

	spinner.Done("Output in " + dir)
	return nil
}

type spinnerProgress struct {
	file    string
	spinner *tui.Spinner
}

func (p *spinnerProgress) Begin(stage string) {
	p.spinner = tui.Start(stage + " " + p.file)
}

func (p *spinnerProgress) End(stage string, failed bool) {
	msg := stage + " " + p.file

	if failed {
		p.spinner.Fail(msg)
	} else {
		p.spinner.Done(msg)
	}
}
