package day08

import (
	_ "embed"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func Solve() (any, any) {
	return shared(input)
}

func shared(input string) (string, string) {
	var seed string
	var start, length int

	for i, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, ": ")

		switch i {
		case 0:
			seed = parts[1]
		case 1:
			start, _ = strconv.Atoi(parts[1])
			start--
		case 2:
			length, _ = strconv.Atoi(parts[1])
		}
	}

	buffer := make([]byte, length)
	seedLen := len(seed)
	result := struct{ first, second string }{}

	for i := range 2 {
		start += i * 100000000000000
		for i := range length {
			buffer[i] = seed[reduce(seedLen, start+i)]
		}

		if i == 0 {
			result.first = string(buffer)
		} else {
			result.second = string(buffer)
		}
	}

	return result.first, result.second
}

func reduce(initialLen, i int) int {
	for i >= initialLen {
		position := i - initialLen

		n := int(math.Sqrt(2*float64(position)+0.25) - 0.5)

		i = (n * (n + 5) / 2) - position
	}

	return i
}
