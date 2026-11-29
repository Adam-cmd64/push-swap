package parser

import (
	"errors"
	"strconv"
	"strings"
)

var ErrInvalid = errors.New("Error")

func ParseArgs(args []string) ([]int, error) {
	var numbers []int
	seen := make(map[int]bool)

	for _, arg := range args {
		fields := strings.Fields(arg)

		if len(fields) == 0 {
			return nil, ErrInvalid
		}
		for _, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				return nil, ErrInvalid
			}
			if seen[n] {
				return nil, ErrInvalid
			}
			seen[n] = true
			numbers = append(numbers, n)
		}
	}
	return numbers, nil
}
