package main

import (
	"fmt"
	"os"
)

func main() {
	// 1. Get command-line arguments (excluding the program name)
	args := os.Args[1:]

	// 2. Check if any arguments were passed
	if len(args) == 0 {
		return
	}

	// 3. TODO: Parse and validate arguments (check for duplicates, non-integers, overflows)
	fmt.Println("Arguments received:", args)

	// 4. TODO: Initialize your stacks (Stack A and Stack B)
	
	// 5. TODO: Run your sorting algorithm
}