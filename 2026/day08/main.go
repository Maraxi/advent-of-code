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
	seedLine, rest, _ := strings.Cut(input, "\n")
	startLine, rest, _ := strings.Cut(rest, "\n")
	lengthLine, _, _ := strings.Cut(rest, "\n")

	seed := seedLine[len("Seed: "):]
	start, _ := strconv.Atoi(startLine[len("Password start: "):])
	length, _ := strconv.Atoi(lengthLine[len("Password length: "):])
	start--

	buffer := make([]byte, 2*length)
	seedLen := len(seed)
	for part := range 2 {
		start += part * 100000000000000
		for i := range length {
			buffer[part*length+i] = seed[reduce(seedLen, start+i)]
		}
	}

	result := string(buffer)
	return result[:length], result[length:]
}

func reduce(initialLen, i int) int {
	for i >= initialLen {
		position := i - initialLen

		n := int(math.Sqrt(2*float64(position)+0.25) - 0.5)

		i = (n * (n + 5) / 2) - position
	}

	return i
}
