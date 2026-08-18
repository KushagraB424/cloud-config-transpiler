package main

import (
	"fmt"
	"io"
	"os"

	"github.com/flatcar/cloud-config-transpiler/pkg/transpiler"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <cloud-config.yaml>\n", os.Args[0])
		os.Exit(1)
	}

	filename := os.Args[1]
	var input []byte
	var err error

	if filename == "-" {
		input, err = io.ReadAll(os.Stdin)
	} else {
		input, err = os.ReadFile(filename)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	output, err := transpiler.Transpile(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error transpiling: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(string(output))
}
