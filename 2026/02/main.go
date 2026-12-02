package main

import (
	_ "embed"
	"flag"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func main() {
	var part int
	flag.IntVar(&part, "part", 0, "part 1 or 2. Pass any other int for both")
	flag.Parse()

	// fmt.Println(input)

	if part != 2 {
		result := part1(input)
		fmt.Println("part 1 result: ", result)
	}
	if part != 1 {
		result := part2(input)
		fmt.Println("part 2 result: ", result)
	}
}

func part1(input string) int {
	pos := 0
	loops := 0

	colors := []byte("roygbv")

	for _, char := range input {
		new_pos := slices.Index(colors, byte(char))
		if new_pos <= pos {
			loops += 1
		}
		pos = new_pos
	}
	return 6*loops + pos
}

func part2(input string) int {
	counts := make(map[byte]int)

	for _, char := range input {
		counts[byte(char)] += 1
	}

	fmt.Printf("%v\n", counts)

	colors := []byte("roygbv")
	choices := []byte("rvbgyo")

	pos := 0
	loops := 0

	for _, color := range choices {
		count := counts[color]

		if count > 0 {
			new_pos := slices.Index(colors, color)
			if new_pos <= pos {
				loops += 1
			}
			pos = new_pos
			loops += count - 1
			fmt.Println(pos, " ", loops)
		}
	}

	return 6*loops + pos
}
