package main

import (
	"io"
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
			// Save originals
			oldArgs, oldStdin, oldStdout, oldStderr := os.Args, os.Stdin, os.Stdout, os.Stderr
			defer func() { os.Args, os.Stdin, os.Stdout, os.Stderr = oldArgs, oldStdin, oldStdout, oldStderr }()

			// Setup args
			os.Args = append([]string{"checker"}, tt.args...)

			// Setup stdin pipe
			r, w, _ := os.Pipe()
			os.Stdin = r
			w.Write([]byte(tt.in))
			w.Close()

			// Setup stdout/stderr pipes
			outR, outW, _ := os.Pipe()
			errR, errW, _ := os.Pipe()
			os.Stdout = outW
			os.Stderr = errW

			// Run main
			done := make(chan bool)
			go func() {
				defer func() { recover() }()
				main()
				done <- true
			}()
			<-done

			// Close writers and read output
			outW.Close()
			errW.Close()
			out, _ := io.ReadAll(outR)
			err, _ := io.ReadAll(errR)
			
			got := string(out) + string(err)
			if !strings.Contains(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
