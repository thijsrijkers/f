package main

import (
	"errors"
	"fmt"
	"os"

	"f/tui"
)

const version = "0.0.1"

func main() {
	tui.Splash()
	err := run(os.Args[1:])
	tui.Wait()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: f <build|version> [flags]")
	}

	switch args[0] {
	case "build":
		return build(args[1:])
	case "version":
		tui.Version(os.Stdout, version)
		return nil
	}
	return fmt.Errorf("unknown command %q", args[0])
}
