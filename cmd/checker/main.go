package main

import (
	"bufio"
	"fmt"
	"os"
	"push-swap/internal/parser"
	"push-swap/internal/stack"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	// 1. Validate and Parse Input
	nums, err := parser.ParseAndValidate(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	a := stack.Stack(nums)
	b := stack.Stack{}

	// 2. Read instructions from Stdin
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		op := strings.TrimSpace(scanner.Text())
		if op == "" {
			continue
		}

		// 3. Execute instruction or throw error if invalid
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
		default:
			fmt.Fprintln(os.Stderr, "Error")
			os.Exit(1)
		}
	}

	// 4. Verify stack is sorted and B is empty
	if isSorted(&a) && len(b) == 0 {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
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
