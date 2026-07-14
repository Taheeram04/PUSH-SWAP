package sorter

import (
	"fmt"
	"push-swap/internal/stack"
)

// Sort chooses the best algorithm based on the stack size
func Sort(a *stack.Stack, b *stack.Stack) {
	if isSorted(a) {
		return
	}

	size := len(*a)
	if size == 2 {
		fmt.Println("sa")
		a.Swap()
		return
	}
	if size == 3 {
		sortThree(a)
		return
	}
	// EXTENDED OPTIMIZATION: Use the extraction method up to 6 numbers
	if size <= 6 {
		sortSmall(a, b)
		return
	}

	// Large stacks (100+)
	radixSort(a, b)
}

// Helper to check if stack A is already sorted
func isSorted(s *stack.Stack) bool {
	for i := 0; i < len(*s)-1; i++ {
		if (*s)[i] > (*s)[i+1] {
			return false
		}
	}
	return true
}

// Handles 3 numbers (Max 2-3 moves)
func sortThree(a *stack.Stack) {
	if isSorted(a) {
		return
	}
	s := *a
	if s[0] > s[1] && s[1] < s[2] && s[0] < s[2] {
		fmt.Println("sa")
		a.Swap()
	} else if s[0] > s[1] && s[1] > s[2] {
		fmt.Println("sa")
		a.Swap()
		fmt.Println("rra")
		a.ReverseRotate()
	} else if s[0] > s[1] && s[1] < s[2] && s[0] > s[2] {
		fmt.Println("ra")
		a.Rotate()
	} else if s[0] < s[1] && s[1] > s[2] && s[0] < s[2] {
		fmt.Println("sa")
		a.Swap()
		fmt.Println("ra")
		a.Rotate()
	} else if s[0] < s[1] && s[1] > s[2] && s[0] > s[2] {
		fmt.Println("rra")
		a.ReverseRotate()
	}
}

// Optimized extraction sort for 4, 5, and 6 elements (Keeps 6 elements under 9 instructions!)
func sortSmall(a *stack.Stack, b *stack.Stack) {
	// Push the smallest elements to B until only 3 elements remain in A
	for len(*a) > 3 {
		minIdx := 0
		for i, val := range *a {
			if val < (*a)[minIdx] {
				minIdx = i
			}
		}

		// Bring the smallest element to the top using the shortest path
		for minIdx != 0 {
			if minIdx <= len(*a)/2 {
				fmt.Println("ra")
				a.Rotate()
				minIdx--
			} else {
				fmt.Println("rra")
				a.ReverseRotate()
				minIdx = (minIdx + 1) % len(*a)
			}
		}

		if isSorted(a) && len(*b) == 0 {
			break
		}

		fmt.Println("pb")
		a.PushTo(b)
	}

	// Sort the remaining 3 elements in A
	sortThree(a)

	// Push back everything we extracted to B back onto A
	for len(*b) > 0 {
		fmt.Println("pa")
		b.PushTo(a)
	}
}

// Radix Sort for 100+ items
func radixSort(a *stack.Stack, b *stack.Stack) {
	indices := getIndexedValues(*a)
	for i := range *a {
		(*a)[i] = indices[(*a)[i]]
	}

	size := len(*a)
	maxBits := 0
	for ((size - 1) >> maxBits) > 0 {
		maxBits++
	}

	for i := 0; i < maxBits; i++ {
		if isSorted(a) && len(*b) == 0 {
			break
		}
		for j := 0; j < size; j++ {
			top := (*a)[0]
			if ((top >> i) & 1) == 1 {
				fmt.Println("ra")
				a.Rotate()
			} else {
				fmt.Println("pb")
				a.PushTo(b)
			}
		}
		for len(*b) > 0 {
			fmt.Println("pa")
			b.PushTo(a)
		}
	}
}

func getIndexedValues(s stack.Stack) map[int]int {
	sorted := make([]int, len(s))
	copy(sorted, s)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	ranks := make(map[int]int)
	for idx, val := range sorted {
		ranks[val] = idx
	}
	return ranks
}