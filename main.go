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
		path, err := filePath(args)
		if err != nil {
			return err
		}
		_ = path
	case "version":
		tui.Version(os.Stdout, version)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}

func filePath(args []string) (string, error) {
	if len(args) < 2 {
		return "", fmt.Errorf("usage: f %s <file.f>", args[0])
	}
	return args[1], nil
}
