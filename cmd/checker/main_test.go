package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestChecker(t *testing.T) {
	tests := []struct {
		name string
		args []string
		in   string
		want string
	}{
		{"no args", []string{}, "", ""},
		{"single", []string{"42"}, "", ""},
		{"sorted", []string{"1", "2", "3"}, "", "OK\n"},
		{"sort ok", []string{"3", "2", "1"}, "pb\nra\npa\n", "OK\n"},
		{"invalid op", []string{"1", "2", "3"}, "sa\ninvalid\n", "Error\n"},
		{"not sorted", []string{"2", "1"}, "sa\n", "KO\n"},
		{"empty lines", []string{"5", "4", "3"}, "\n\nra\n\nrra\n\n", "OK\n"},
		{"invalid input", []string{"0", "one", "2"}, "", "Error\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldArgs, oldStdin, oldStdout, oldStderr := os.Args, os.Stdin, os.Stdout, os.Stderr
			defer func() { os.Args, os.Stdin, os.Stdout, os.Stderr = oldArgs, oldStdin, oldStdout, oldStderr }()

			os.Args = append([]string{"checker"}, tt.args...)
			os.Stdin = bytes.NewBufferString(tt.in)

			out, err := &bytes.Buffer{}, &bytes.Buffer{}
			os.Stdout, os.Stderr = out, err

			func() {
				defer func() { recover() }()
				main()
			}()

			if got := out.String() + err.String(); !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
