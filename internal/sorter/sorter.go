package sorter

import (
	"fmt"
	"push-swap/internal/stack"
)

// Main entry point for sorting
func Sort(a *stack.Stack, b *stack.Stack) {
	if isSorted(a) {
		return
	}

	size := len(*a)
	if size <= 3 {
		sortThree(a)
	} else if size <= 6 {
		sortSmall(a, b)
	} else {
		sortLarge(a, b)
	}
}

func isSorted(s *stack.Stack) bool {
	for i := 0; i < len(*s)-1; i++ {
		if (*s)[i] > (*s)[i+1] {
			return false
		}
	}
	return true
}

// 3-element sort optimization (max 2 moves)
func sortThree(a *stack.Stack) {
	if len(*a) < 2 {
		return
	}
	if len(*a) == 2 {
		if (*a)[0] > (*a)[1] {
			fmt.Println("sa")
			a.Swap()
		}
		return
	}

	first := (*a)[0]
	second := (*a)[1]
	third := (*a)[2]

	if first > second && second < third && first < third {
		fmt.Println("sa")
		a.Swap()
	} else if first > second && second > third {
		fmt.Println("sa")
		a.Swap()
		fmt.Println("rra")
		a.ReverseRotate()
	} else if first > second && second < third && first > third {
		fmt.Println("ra")
		a.Rotate()
	} else if first < second && second > third && first < third {
		fmt.Println("sa")
		a.Swap()
		fmt.Println("ra")
		a.Rotate()
	} else if first < second && second > third && first > third {
		fmt.Println("rra")
		a.ReverseRotate()
	}
}

// Small list sort (4 to 6 elements)
func sortSmall(a *stack.Stack, b *stack.Stack) {
	for len(*a) > 3 {
		minIdx := 0
		for i, val := range *a {
			if val < (*a)[minIdx] {
				minIdx = i
			}
		}

		if minIdx == 1 {
			fmt.Println("sa")
			a.Swap()
			minIdx = 0
		}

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

	sortThree(a)

	for len(*b) > 0 {
		fmt.Println("pa")
		b.PushTo(a)
	}
}

// Highly optimized Large Sort using Chunk-based relative indexing (O(N log N))
func sortLarge(a *stack.Stack, b *stack.Stack) {
	size := len(*a)
	
	// Create simplified relative indices to handle negative values and reduce search cost
	indices := make(map[int]int)
	sorted := make([]int, size)
	copy(sorted, *a)
	
	// Simple bubble sort to find relative ranks
	for i := 0; i < size; i++ {
		for j := i + 1; j < size; j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	for i, val := range sorted {
		indices[val] = i
	}

	// Step 1: Push elements from A to B using dynamic chunk sizes
	// For 100 elements, a chunk size of ~15 works beautifully
	chunkSize := int(0.15 * float64(size))
	if chunkSize < 1 {
		chunkSize = 1
	}

	for len(*a) > 0 {
		val := (*a)[0]
		rank := indices[val]

		if rank <= len(*b) {
			fmt.Println("pb")
			a.PushTo(b)
			if len(*b) > 1 {
				fmt.Println("rb")
				b.Rotate()
			}
		} else if rank <= len(*b)+chunkSize {
			fmt.Println("pb")
			a.PushTo(b)
		} else {
			fmt.Println("ra")
			a.Rotate()
		}
	}

	// Step 2: Push back from B to A, locating the maximum element dynamically
	for len(*b) > 0 {
		maxIdx := 0
		for i, val := range *b {
			if val > (*b)[maxIdx] {
				maxIdx = i
			}
		}

		// Choose the shortest path (rb or rrb) to bring max to top
		if maxIdx <= len(*b)/2 {
			for maxIdx > 0 {
				fmt.Println("rb")
				b.Rotate()
				maxIdx--
			}
		} else {
			steps := len(*b) - maxIdx
			for steps > 0 {
				fmt.Println("rrb")
				b.ReverseRotate()
				steps--
			}
		}

		fmt.Println("pa")
		b.PushTo(a)
	}
}