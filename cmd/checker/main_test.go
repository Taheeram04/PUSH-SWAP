package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestChecker(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		input      string // operations from stdin
		wantOutput string
		wantErr    bool
	}{
		{
			name:       "no arguments",
			args:       []string{},
			input:      "",
			wantOutput: "",
			wantErr:    false,
		},
		{
			name:       "invalid input",
			args:       []string{"0", "one", "2"},
			input:      "",
			wantOutput: "Error\n",
			wantErr:    true,
		},
		{
			name:       "single number",
			args:       []string{"42"},
			input:      "",
			wantOutput: "",
			wantErr:    false,
		},
		{
			name:       "already sorted - no ops",
			args:       []string{"1", "2", "3"},
			input:      "",
			wantOutput: "OK\n",
			wantErr:    false,
		},
		{
			name:       "simple sort - should be OK",
			args:       []string{"3", "2", "1"},
			input:      "pb\nra\npa\n",
			wantOutput: "OK\n",
			wantErr:    false,
		},
		{
			name:       "invalid operation",
			args:       []string{"1", "2", "3"},
			input:      "sa\ninvalid\n",
			wantOutput: "Error\n",
			wantErr:    true,
		},
		{
			name:       "KO - not sorted",
			args:       []string{"2", "1"},
			input:      "sa\n",
			wantOutput: "KO\n",
			wantErr:    false,
		},
		{
			name:       "empty lines and whitespace",
			args:       []string{"5", "4", "3"},
			input:      "\n\nra\n\nrra\n\n",
			wantOutput: "OK\n",
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original os.Args, os.Stdin, etc.
			oldArgs := os.Args
			oldStdin := os.Stdin
			oldStdout := os.Stdout
			oldStderr := os.Stderr

			defer func() {
				os.Args = oldArgs
				os.Stdin = oldStdin
				os.Stdout = oldStdout
				os.Stderr = oldStderr
			}()

			// Prepare os.Args
			os.Args = append([]string{"checker"}, tt.args...)

			// Prepare stdin
			stdin := bytes.NewBufferString(tt.input)
			os.Stdin = stdin

			// Capture output
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			os.Stdout = stdout
			os.Stderr = stderr

			// Run main (recover from os.Exit)
			exitCode := 0
			func() {
				defer func() {
					if r := recover(); r != nil {
						// os.Exit was called
						exitCode = 1
					}
				}()
				main()
			}()

			outStr := stdout.String()
			errStr := stderr.String()

			if tt.wantErr {
				if exitCode == 0 && errStr == "" {
					t.Errorf("expected error, got none")
				}
			} else {
				if exitCode != 0 {
					t.Errorf("unexpected exit")
				}
			}

			if outStr != tt.wantOutput && !tt.wantErr {
				t.Errorf("output mismatch\ngot: %q\nwant: %q", outStr, tt.wantOutput)
			}

			// For error cases check stderr
			if tt.wantErr && !strings.Contains(errStr, "Error") {
				t.Errorf("expected 'Error' in stderr, got: %q", errStr)
			}
		})
	}
}
