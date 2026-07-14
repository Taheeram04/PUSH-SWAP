package sorter

import (
	"io"
	"os"
	"push-swap/internal/stack"
	"strings"
	"testing"
)

func TestIsSorted(t *testing.T) {
	tests := []struct {
		s    []int
		want bool
	}{
		{[]int{}, true},
		{[]int{42}, true},
		{[]int{1, 2, 3}, true},
		{[]int{3, 2, 1}, false},
		{[]int{1, 3, 2}, false},
	}
	for _, tt := range tests {
		s := stack.Stack(tt.s)
		if got := isSorted(&s); got != tt.want {
			t.Errorf("isSorted(%v) = %v, want %v", tt.s, got, tt.want)
		}
	}
}

func TestSort(t *testing.T) {
	tests := []struct {
		name string
		in   []int
	}{
		{"sorted", []int{1, 2, 3, 4, 5}},
		{"reverse3", []int{3, 2, 1}},
		{"reverse5", []int{5, 4, 3, 2, 1}},
		{"reverse7", []int{7, 6, 5, 4, 3, 2, 1}},
		{"mixed", []int{3, 1, 5, 2, 4}},
		{"negatives", []int{-3, 5, -1, 2, 0}},
		{"four", []int{4, 3, 2, 1}},
		{"six", []int{6, 5, 4, 3, 2, 1}},
		{"ten", []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Original stack for sorting
			a := stack.Stack(tt.in)
			b := stack.Stack{}

			// Copy for executing ops later
			orig := make(stack.Stack, len(tt.in))
			copy(orig, a)

			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			Sort(&a, &b)

			w.Close()
			os.Stdout = old
			out, _ := io.ReadAll(r)

			// Reset stacks to original
			a = stack.Stack(tt.in)
			b = stack.Stack{}

			// Execute ops on the copy
			for _, op := range strings.Fields(string(out)) {
				switch op {
				case "sa":
					a.Swap()
				case "sb":
					b.Swap()
				case "ss":
					a.Swap()
					b.Swap()
				case "pa":
					b.PushTo(&a)
				case "pb":
					a.PushTo(&b)
				case "ra":
					a.Rotate()
				case "rb":
					b.Rotate()
				case "rr":
					a.Rotate()
					b.Rotate()
				case "rra":
					a.ReverseRotate()
				case "rrb":
					b.ReverseRotate()
				case "rrr":
					a.ReverseRotate()
					b.ReverseRotate()
				}
			}

			if !isSorted(&a) || len(b) != 0 {
				t.Errorf("not sorted: a=%v, b=%v", a, b)
			}
			if len(a) != len(tt.in) {
				t.Errorf("len=%d, want %d", len(a), len(tt.in))
			}
		})
	}
}

func BenchmarkSort(b *testing.B) {
	null, _ := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	old := os.Stdout
	defer func() { os.Stdout = old }()

	for i := 0; i < b.N; i++ {
		a := stack.Stack([]int{100, 99, 98, 97, 96, 95, 94, 93, 92, 91, 90, 89, 88, 87, 86, 85, 84, 83, 82, 81})
		s := stack.Stack{}
		os.Stdout = null
		Sort(&a, &s)
	}
}
