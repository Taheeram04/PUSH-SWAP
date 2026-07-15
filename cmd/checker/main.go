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
	// 1. If no arguments are given, checker stops and displays nothing.
	if len(args) == 0 {
		return
	}

	// 2. CRITICAL AUDIT FIX: Validate and Parse Input FIRST.
	// This ensures that "./checker '0 one 2 3'" immediately prints "Error" and exits.
	nums, err := parser.ParseAndValidate(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	// 3. If there is only 1 valid number, it's already sorted. Exit silently.
	if len(nums) <= 1 {
		return
	}

	a := stack.Stack(nums)
	b := stack.Stack{}

	// 4. Now that arguments are verified, read instructions from Stdin
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		op := strings.ReplaceAll(scanner.Text(), "\r", "")
		op = strings.TrimSpace(op)

		if op == "" {
			continue
		}

		// Apply instructions to the stacks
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

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	// 5. Verify stack is sorted and B is empty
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
