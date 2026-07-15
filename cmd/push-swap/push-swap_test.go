package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := exec.Command("go", "build", "-o", "push-swap-test").Run(); err != nil {
		panic(err)
	}
	m.Run()
}

func run(args ...string) (string, string, int) {
	cmd := exec.Command("./push-swap-test", args...)
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	exitCode := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		exitCode = exitErr.ExitCode()
	}
	return out.String(), errOut.String(), exitCode
}

func TestNoArgs(t *testing.T) {
	out, _, code := run()
	if out != "" || code != 0 {
		t.Errorf("no args: got out=%q code=%d, want empty output and code 0", out, code)
	}
}

func TestValidArgs(t *testing.T) {
	_, errOut, code := run("2", "1", "3")
	if code != 0 || errOut != "" {
		t.Errorf("valid args: got code=%d stderr=%q, want code 0 and no stderr", code, errOut)
	}
}

func TestInvalidArgs(t *testing.T) {
	_, errOut, code := run("1", "abc")
	if code == 0 || !strings.Contains(errOut, "Error") {
		t.Errorf("invalid args: got code=%d stderr=%q, want non-zero code and 'Error'", code, errOut)
	}
}

func TestDuplicateArgs(t *testing.T) {
	_, errOut, code := run("1", "1")
	if code == 0 || !strings.Contains(errOut, "Error") {
		t.Errorf("duplicate args: got code=%d stderr=%q, want non-zero code and 'Error'", code, errOut)
	}
}
