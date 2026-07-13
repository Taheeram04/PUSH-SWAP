package stack

import "fmt"

// Stack represents our push-swap integer stack
type Stack []int

// PushTop adds an element to the top of the stack
func (s *Stack) PushTop(val int) {
	*s = append([]int{val}, *s...)
}

// PopTop removes and returns the top element of the stack
func (s *Stack) PopTop() (int, bool) {
	if len(*s) == 0 {
		return 0, false
	}
	val := (*s)[0]
	*s = (*s)[1:]
	return val, true
}

// Swap swaps the first 2 elements of the stack (sa / sb)
func (s *Stack) Swap() {
	if len(*s) < 2 {
		return
	}
	(*s)[0], (*s)[1] = (*s)[1], (*s)[0]
}

// Rotate shifts up all elements by 1 (ra / rb)
func (s *Stack) Rotate() {
	if len(*s) < 2 {
		return
	}
	first := (*s)[0]
	*s = append((*s)[1:], first)
}

// ReverseRotate shifts down all elements by 1 (rra / rrb)
func (s *Stack) ReverseRotate() {
	if len(*s) < 2 {
		return
	}
	lastIdx := len(*s) - 1
	last := (*s)[lastIdx]
	*s = append([]int{last}, (*s)[:lastIdx]...)
}

// --- Combined Operations ---

// PushTo moves the top element from this stack to another stack (pa / pb)
func (from *Stack) PushTo(to *Stack) {
	val, ok := from.PopTop()
	if !ok {
		return
	}
	to.PushTop(val)
}
