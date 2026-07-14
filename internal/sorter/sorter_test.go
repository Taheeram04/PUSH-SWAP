package sorter

import (
	"os"
	"push-swap/internal/stack"
	"testing"
)

// runSorted silences the "sa/sb/pa/..." move output printed to stdout
// during Sort, since we only care whether the end result is sorted.
func runSorted(t *testing.T, a *stack.Stack, b *stack.Stack) {
	t.Helper()
	old := os.Stdout
	_, w, _ := os.Pipe()
	os.Stdout = w
	Sort(a, b)
	os.Stdout = old
	w.Close()

	if !isSorted(a) || len(*b) != 0 {
		t.Errorf("not sorted: a=%v, b=%v", *a, *b)
	}
}

func TestSort(t *testing.T) {
	tests := map[string][]int{
		"empty":        {},
		"single":       {1},
		"already":      {1, 2, 3},
		"reverse3":     {3, 2, 1},
		"three_mixed":  {1, 3, 2},
		"small4":       {4, 2, 1, 3},
		"small6":       {6, 5, 4, 3, 2, 1},
		"mixed":        {3, 2, 1, 4, 5},
		"large":        {5, 1, 9, 3, 7, 4, 8, 2, 6},
		"negatives":    {-3, 2, 0, 5, -1},
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			a := stack.Stack(append([]int{}, input...))
			b := stack.Stack{}
			runSorted(t, &a, &b)
		})
	}
}