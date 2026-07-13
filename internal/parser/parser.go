package parser

import (
	"strconv"
	"strings"
)

// ParseAndValidate parses the input arguments into a slice of integers.
// It returns an error if any argument is invalid, duplicated, or not an integer.
func ParseAndValidate(args []string) ([]int, error) {
	var rawNumbers []string

	// If arguments are passed as a single string like "./push-swap '2 1 3'", split them
	for _, arg := range args {
		fields := strings.Fields(arg)
		rawNumbers = append(rawNumbers, fields...)
	}

	var result []int
	seen := make(map[int]bool)

	for _, raw := range rawNumbers {
		// 1. Check if it's a valid integer (also catches non-ints like "one")
		val, err := strconv.Atoi(raw)
		if err != nil {
			return nil, err
		}

		// 2. Check for duplicates
		if seen[val] {
			return nil, strconv.ErrSyntax // Quick way to return a generic error
		}
		seen[val] = true
		result = append(result, val)
	}

	return result, nil
}
