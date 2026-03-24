// Package spec2md provides the CLI entry point for the spec2md tool.
package spec2md

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/dungnguyen18-ntq/spec2md/internal/converter"
)

// Execute runs the spec2md CLI. It returns an error if the command fails.
func Execute() error {
	fs := flag.NewFlagSet("spec2md", flag.ContinueOnError)
	output := fs.String("o", "", "output file (default: stdout)")
	help := fs.Bool("h", false, "show help")

	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}

	if *help || fs.NArg() == 0 {
		printUsage(fs)
		return nil
	}

	inputFile := fs.Arg(0)
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("reading input file: %w", err)
	}

	md, err := converter.Convert(data)
	if err != nil {
		return fmt.Errorf("converting spec: %w", err)
	}

	var w io.Writer = os.Stdout
	if *output != "" {
		f, err := os.Create(*output)
		if err != nil {
			return fmt.Errorf("creating output file: %w", err)
		}
		defer f.Close()
		w = f
	}

	_, err = fmt.Fprint(w, md)
	return err
}

func printUsage(fs *flag.FlagSet) {
	fmt.Fprintf(os.Stderr, `spec2md - Convert specification files to Markdown

Usage:
  spec2md [options] <input-file>

Options:
`)
	fs.PrintDefaults()
	fmt.Fprintln(os.Stderr, `
Examples:
  spec2md spec.yaml
  spec2md -o output.md spec.yaml`)
}

// ErrUnsupportedFormat is returned when the input format is not supported.
var ErrUnsupportedFormat = errors.New("unsupported format")
