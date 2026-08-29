package main

import (
	"bytes"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRunToRoman(t *testing.T) {
	code, stdout, stderr := runCLI("1987", "--to", "roman")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %q)", code, stderr)
	}
	if strings.TrimSpace(stdout) != "MCMLXXXVII" {
		t.Fatalf("stdout = %q, want MCMLXXXVII", stdout)
	}
}

func TestRunDefaultTarget(t *testing.T) {
	code, stdout, _ := runCLI("4")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if strings.TrimSpace(stdout) != "IV" {
		t.Fatalf("stdout = %q, want IV", stdout)
	}
}

func TestRunToInt(t *testing.T) {
	code, stdout, _ := runCLI("mcmlxxxvii", "--to", "int")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if strings.TrimSpace(stdout) != "1987" {
		t.Fatalf("stdout = %q, want 1987", stdout)
	}
}

func TestRunHelp(t *testing.T) {
	code, stdout, _ := runCLI("--help")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "--to") {
		t.Fatalf("stdout = %q, want usage text", stdout)
	}
}

func TestRunFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{name: "out of range", args: []string{"0"}, want: 1},
		{name: "bad integer", args: []string{"nineteen"}, want: 1},
		{name: "bad numeral", args: []string{"IIII", "--to", "int"}, want: 1},
		{name: "unknown target", args: []string{"5", "--to", "hex"}, want: 2},
		{name: "missing value", args: []string{"--to", "roman"}, want: 2},
		{name: "unknown flag", args: []string{"5", "--fast"}, want: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := runCLI(tc.args...)
			if code != tc.want {
				t.Fatalf("exit code = %d, want %d", code, tc.want)
			}
			if strings.TrimSpace(stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}
}
