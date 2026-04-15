// jsonflatten is a CLI tool for flattening nested JSON structures.
// It reads JSON from stdin or a file and outputs flattened JSON with dot-notation keys.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"jsonflatten/pkg/flatten"
)

func main() {
	var (
		separator = flag.String("separator", ".", "Separator for nested keys (default: .)")
		prefix    = flag.String("prefix", "", "Prefix to prepend to all keys")
		pretty    = flag.Bool("pretty", false, "Pretty print output with indentation")
		brackets  = flag.Bool("brackets", false, "Use bracket notation for arrays (e.g., items[0])")
		maxDepth  = flag.Int("max-depth", 0, "Maximum recursion depth (0 = unlimited)")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [file]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Flatten nested JSON structures to dot-notation key-value pairs.\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s input.json                    # Flatten file\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  cat input.json | %s              # Flatten from stdin\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -pretty -prefix=APP config.json\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -separator=_ -brackets data.json\n", os.Args[0])
	}

	flag.Parse()

	// Read input
	input, err := readInput(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Configure
	cfg := &flatten.Config{
		Separator:            *separator,
		Prefix:               *prefix,
		MaxDepth:             *maxDepth,
		UseBracketsForArrays: *brackets,
	}

	// Process
	var output []byte
	if *pretty {
		output, err = flatten.FlattenJSONPretty(input, cfg)
	} else {
		output, err = flatten.FlattenJSON(input, cfg)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Output
	fmt.Println(string(output))
}

// readInput reads from file if provided, otherwise from stdin.
func readInput(filename string) ([]byte, error) {
	var reader io.Reader

	if filename == "" {
		// Read from stdin
		reader = os.Stdin
	} else {
		// Read from file
		file, err := os.Open(filename)
		if err != nil {
			return nil, fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()
		reader = file
	}

	return io.ReadAll(reader)
}
