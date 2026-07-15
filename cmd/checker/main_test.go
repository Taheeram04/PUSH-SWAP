package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := exec.Command("go", "build", "-o", "checker-test").Run(); err != nil {
		panic(err)
	}
	m.Run()
}

func runChecker(stdin string, args ...string) (stdout, stderr string) {
	cmd := exec.Command("./checker-test", args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	cmd.Run()
	return out.String(), errOut.String()
}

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
			out, errOut := runChecker(tt.in, tt.args...)
			got := out + errOut
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
