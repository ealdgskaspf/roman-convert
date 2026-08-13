package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `roman converts between integers and Roman numerals.

Usage:
  roman <value> --to roman
  roman <value> --to int

Examples:
  roman 1987 --to roman
  roman MCMLXXXVII --to int
`

func run(args []string, stdout, stderr io.Writer) int {
	target := "roman"
	var positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--to":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "error: --to requires a value")
				return 2
			}
			i++
			target = args[i]
		case strings.HasPrefix(arg, "--to="):
			target = strings.TrimPrefix(arg, "--to=")
		case arg == "-h" || arg == "--help":
			fmt.Fprint(stdout, usage)
			return 0
		case len(arg) > 1 && strings.HasPrefix(arg, "-"):
			fmt.Fprintf(stderr, "error: unknown flag %q\n", arg)
			return 2
		default:
			positional = append(positional, arg)
		}
	}

	if len(positional) != 1 {
		fmt.Fprintf(stderr, "error: expected exactly one value, got %d\n", len(positional))
		return 2
	}
	input := positional[0]

	switch strings.ToLower(target) {
	case "roman":
		number, err := strconv.Atoi(input)
		if err != nil {
			fmt.Fprintf(stderr, "error: %q is not an integer\n", input)
			return 1
		}
		result, err := ToRoman(number)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, result)
	case "int":
		number, err := FromRoman(input)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, number)
	default:
		fmt.Fprintf(stderr, "error: unknown target %q\n", target)
		return 2
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
