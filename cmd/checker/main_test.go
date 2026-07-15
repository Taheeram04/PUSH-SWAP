package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestHelperProcess is not a real test. It's re-executed as a subprocess by the
// tests below (the standard pattern for testing a `main` package whose main()
// calls os.Exit and reads the real os.Args / os.Stdin).
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	// Everything after "--" in os.Args is the real argv for checker.
	args := os.Args
	for i, a := range args {
		if a == "--" {
			os.Args = append([]string{args[0]}, args[i+1:]...)
			break
		}
	}

	main()
	os.Exit(0)
}

// runChecker runs the checker's main() in a subprocess with the given
// command-line args and stdin, and returns stdout, stderr and the exit code.
func runChecker(t *testing.T, stdin string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()

	cmdArgs := append([]string{"-test.run=TestHelperProcess", "--"}, args...)
	cmd := exec.Command(os.Args[0], cmdArgs...)
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS=1")
	cmd.Stdin = strings.NewReader(stdin)

	var outBuf, errBuf strings.Builder
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	exitCode = 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run helper process: %v", err)
		}
	}

	return outBuf.String(), errBuf.String(), exitCode
}

func TestChecker_OK(t *testing.T) {
	tests := []struct {
		name  string
		arg   string
		instr string
	}{
		{"already sorted, no instructions", "1 2 3 4 5", ""},
		{"known correct manual sequence", "3 2 1 0", "rra\npb\nsa\nrra\npa"},
		{"negative numbers sorted correctly", "-5 -1 -3", "sa\nra"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runChecker(t, tt.instr, tt.arg)
			if got := strings.TrimSpace(stdout); got != "OK" {
				t.Errorf("stdout = %q, want %q (stderr=%q, exit=%d)", got, "OK", stderr, code)
			}
			if stderr != "" {
				t.Errorf("unexpected stderr: %q", stderr)
			}
			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
		})
	}
}

// A single-element (or empty) stack is already sorted by definition, but
// main.go returns before printing anything in that case (see main.go:27-30) —
// it does not print "OK". This test locks in that silent-exit behavior.
func TestChecker_SingleElement_SilentOK(t *testing.T) {
	stdout, stderr, code := runChecker(t, "", "42")
	if stdout != "" {
		t.Errorf("stdout = %q, want empty (single element exits silently)", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}

func TestChecker_KO(t *testing.T) {
	tests := []struct {
		name  string
		arg   string
		instr string
	}{
		{"no instructions, unsorted stack", "3 2 1", ""},
		{"incomplete sequence", "3 2 1 0", "sa"},
		{"leaves elements in stack b", "2 1", "pb"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runChecker(t, tt.instr, tt.arg)
			if got := strings.TrimSpace(stdout); got != "KO" {
				t.Errorf("stdout = %q, want %q (stderr=%q, exit=%d)", got, "KO", stderr, code)
			}
			if code != 0 {
				t.Errorf("exit code = %d, want 0", code)
			}
		})
	}
}

func TestChecker_Error(t *testing.T) {
	tests := []struct {
		name  string
		arg   string
		instr string
	}{
		{"non-integer token", "1 two 3", "sa"},
		{"duplicate numbers", "1 2 2 3", "sa"},
		{"integer overflow", "99999999999999999999 1 2", "sa"},
		{"unknown instruction", "3 2 1", "xx"},
		{"unknown instruction after valid ones", "3 2 1", "sa\nra\nfoo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := runChecker(t, tt.instr, tt.arg)
			if got := strings.TrimSpace(stderr); got != "Error" {
				t.Errorf("stderr = %q, want %q", got, "Error")
			}
			if stdout != "" {
				t.Errorf("unexpected stdout: %q", stdout)
			}
			if code == 0 {
				t.Errorf("exit code = %d, want non-zero", code)
			}
		})
	}
}

func TestChecker_NoArguments(t *testing.T) {
	stdout, stderr, code := runChecker(t, "sa\n")
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
}