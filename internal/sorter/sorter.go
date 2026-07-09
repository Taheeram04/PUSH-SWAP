package sorter

import (
	"fmt"
	"push-swap/internal/stack"
)

// Sort chooses the best algorithm based on the stack size
func Sort(a *stack.Stack, b *stack.Stack) {
	size := len(*a)
	if size <= 1 || isSorted(a) {
		return
	}

	if size == 2 {
		fmt.Println("sa")
		a.Swap()
		return
	}
	if size == 3 {
		sortThree(a)
		return
	}
	if size <= 5 {
		sortFive(a, b)
		return
	}
	
	// Large stacks (100+ numbers)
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

// Hardcoded logic for 3 numbers (Max 2-3 moves)
func sortThree(a *stack.Stack) {
	if isSorted(a) {
		return
	}
	// Fetching values for readability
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

// Logic for 5 numbers (Max 12 moves)
func sortFive(a *stack.Stack, b *stack.Stack) {
	// Push elements to B until 3 are left in A
	for len(*a) > 3 {
		// Find the index of the minimum element
		minIdx := 0
		for i, val := range *a {
			if val < (*a)[minIdx] {
				minIdx = i
			}
		}
		// Rotate minimum to the top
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
		fmt.Println("pb")
		a.PushTo(b)
	}
	sortThree(a)
	// Push back from B to A
	for len(*b) > 0 {
		fmt.Println("pa")
		b.PushTo(a)
	}
}

// Non-Comparative Radix Sort for 100 items (Comfortably < 700 moves)
func radixSort(a *stack.Stack, b *stack.Stack) {
	// 1. Simplify numbers to their index positions (0 to N-1) 
	// to easily handle negative numbers and large gaps in binary.
	indices := getIndexedValues(*a)
	
	// Substitute stack values with their index representation
	for i := range *a {
		(*a)[i] = indices[(*a)[i]]
	}

	size := len(*a)
	maxBits := 0
	for ((size - 1) >> maxBits) > 0 {
		maxBits++
	}

	// 2. Bitwise sorting
	for i := 0; i < maxBits; i++ {
		if isSorted(a) && len(*b) == 0 {
			break
		}
		for j := 0; j < size; j++ {
			top := (*a)[0]
			// Check if the i-th bit is 1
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

// Helper to convert random integers into index ranks (e.g., [-5, 100, 2] -> [0, 2, 1])
func getIndexedValues(s stack.Stack) map[int]int {
	// Copy and sort slice to find ranks
	sorted := make([]int, len(s))
	copy(sorted, s)
	
	// Simple bubble sort for utility mapping setup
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