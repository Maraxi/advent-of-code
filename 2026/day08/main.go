package day08

import (
	_ "embed"
	"fmt"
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
		case 2:
			length, _ = strconv.Atoi(parts[1])
		}
	}

	// start += 100000000000000

	buffer := make([]byte, start+length+1)
	copy(buffer, seed)

	position := len(seed)

	fmt.Println(string(buffer), position)
	for i := 0; position < len(buffer); i++ {
		for j := 2 * i; j >= i && position < len(buffer); j-- {
			buffer[position] = buffer[j]
			position++
		}
		// fmt.Println(string(buffer), position)
	}

	return fmt.Sprint(string(buffer[start-1 : start-1+length]))
}
