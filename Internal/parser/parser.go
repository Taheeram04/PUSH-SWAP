package parser

import (
	"strconv"
	"strings"
)

func ParseAndValidate(args []string) ([]int, error) {
	var tokens []string
	for _, arg := range args {
		fields := strings.Fields(arg)
		if len(fields) == 0 {
			continue
		}
		tokens = append(tokens, fields...)
	}

	var result []int
	seen := make(map[int]bool)

	for _, token := range tokens {
		val, err := strconv.Atoi(token)
		if err != nil {
			return nil, err
		}
		if seen[val] {
			return nil, strconv.ErrSyntax
		}
		seen[val] = true
		result = append(result, val)
	}

	return result, nil
}
