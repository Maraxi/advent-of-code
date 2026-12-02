package day02

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func Solve() (int, int) {
	return part1(input), part2(input)
}

func part1(input string) int {
	pos := 0
	loops := 0

	const colors = "roygbv"

	for _, char := range input {
		newPos := strings.IndexRune(colors, char)

		if newPos <= pos {
			loops++
		}
		pos = newPos
	}
	return 6*loops + pos
}

func part2(input string) int {
	counts := [128]int{}

	for _, char := range input {
		counts[char]++
	}

	const colors = "roygbv"
	const choices = "rvbgyo"

	pos := 0
	loops := 0

	for _, color := range choices {
		count := counts[color]

		if count > 0 {
			newPos := strings.IndexRune(colors, color)

			if newPos <= pos {
				loops++
			}
			pos = newPos

			loops += count - 1
		}
	}

	return 6*loops + pos
}
