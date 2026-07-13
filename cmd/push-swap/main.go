package main

import (
	"fmt"
	"os"
	"push-swap/internal/parser"
	"push-swap/internal/sorter"
	"push-swap/internal/stack"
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

	// 2. Initialize Stacks
	a := stack.Stack(nums)
	b := stack.Stack{}

	// 3. Sort and print instructions
	sorter.Sort(&a, &b)
}
