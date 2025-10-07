package utils

import (
	"os"
	"strconv"
	"strings"
)

func ParseData() ([]int, error) {
	if len(os.Args) != 2 {
		return nil, nil
	}
	Args := os.Args[1]
	Arguments := strings.Fields(Args)

	integers, err := stringsToIntegers(Arguments)
	if err != nil {
		return nil, err
	}
	return integers, nil

}

func stringsToIntegers(lines []string) ([]int, error) {
	integers := make([]int, 0, len(lines))
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		integers = append(integers, n)
	}
	return integers, nil
}
