package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Parse command-line arguments to build your initial Stack A
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	
	// TODO: Validate arguments and fill Stack A just like in push-swap

	// 2. Read instructions from standard input (stdin)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		operation := strings.TrimSpace(scanner.Text())
		if operation == "" {
			continue
		}

		// 3. TODO: Execute the operation on your stacks
		// Example:
		// switch operation {
		// case "sa":  executeSa()
		// case "pb":  executePb()
		// ...
		// default: 
		//     fmt.Fprintln(os.Stderr, "Error")
		//     os.Exit(1)
		// }
		fmt.Println("Received operation:", operation)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}

	// 4. TODO: Check if Stack A is sorted and Stack B is empty
	// if isSorted && stackBIsEmpty {
	//     fmt.Println("OK")
	// } else {
	//     fmt.Println("KO")
	// }
}