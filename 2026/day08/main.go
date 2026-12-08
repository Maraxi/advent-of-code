package day08

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func Solve() (any, any) {
	return part1(input), part2(input)
}

func part1(input string) string {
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

	buffer := make([]byte, start+length)
	copy(buffer, seed)

	position := len(seed)

	fmt.Println(string(buffer), position)
	for i := 0; position < len(buffer); i++ {
		for j := 2 * i; j >= i && position < len(buffer); j-- {
			buffer[position] = buffer[j]
			position++
		}
	}

	return fmt.Sprint(string(buffer[start:]))
}

func reduce(initialLen, i int) int {
	for i >= initialLen {
		position := i - initialLen

		quad := 2*float64(position) + 0.25
		n := int(math.Sqrt(quad) - 0.5)

		sum := n * (n + 1) / 2

		i = position - sum
		i = 2*n - i
	}

	return i
}

func part2(input string) string {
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

	start += 100000000000000

	buffer := make([]byte, length)
	seedLen := len(seed)
	for i := range length {
		buffer[i] = seed[reduce(seedLen, start+i)]
	}

	return fmt.Sprint(string(buffer))
}
