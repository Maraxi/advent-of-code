package day05

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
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

type button struct{ press func(int) int }

func parse(input string) []button {
	buttons := make([]button, 0)

	for word := range strings.SplitSeq(input, " ") {
		button := button{}
		if len(word) == 3 {
			num := int(word[1] - '0')
			button.press = func(arg int) int {
				if arg >= 1000 {
					return arg
				}
				return 10*arg + num
			}
		} else if len(word) == 4 {
			if word[1] == '*' {
				num := int(word[2] - '0')
				button.press = func(arg int) int {
					newVal := arg * num
					if newVal >= 10000 {
						return arg
					}
					return newVal
				}
			} else if word[1] == '/' {
				num := int(word[2] - '0')
				button.press = func(arg int) int { return arg / num }
			} else {
				fmt.Println("unknown button", word)
			}
		} else if len(word) == 5 {
			if word == "[oct]" {
				button.press = func(arg int) int {
					octal := strconv.FormatInt(int64(arg), 8)
					res, _ := strconv.ParseInt(octal, 10, 64)
					newVal := int(res)

					if newVal >= 10000 {
						return arg
					}
					return newVal
				}
			} else {
				fmt.Println("unknown button", word)
			}
		} else if len(word) == 6 {
			if word == "[bksp]" {
				button.press = func(arg int) int { return arg / 10 }
			} else if word[2:4] == "->" {
				button.press = func(arg int) int {
					str := strconv.Itoa(arg)
					replaced := strings.ReplaceAll(str, word[1:2], word[4:5])
					res, _ := strconv.Atoi(replaced)
					return res
				}
			} else {
				fmt.Println("unknown button", word)
			}
		} else {
			fmt.Println("unknown button", word)
		}
		buttons = append(buttons, button)
	}
	return buttons
}

func part1(input string) int {
	buttons := parse(input)

	results := make([]int, 0)
	results = append(results, 0)

	start := 0
	end := 1

	for range 3 {
		for i := start; i < end; i++ {
			val := results[i]
			for j := range len(buttons) {
				newVal := buttons[j].press(val)
				if !slices.Contains(results, newVal) {
					results = append(results, newVal)
				}
			}
		}
		start = end
		end = len(results)
	}

	result := 0
	for _, val := range results {
		result += val
	}

	return result
}

func part2(input string) int {
	buttons := parse(input)

	results := make([]int, 0)
	results = append(results, 0)

	start := 0
	end := 1

	for {
		for i := start; i < end; i++ {
			val := results[i]
			for j := range len(buttons) {
				newVal := buttons[j].press(val)
				if !slices.Contains(results, newVal) {
					results = append(results, newVal)
				}
			}
		}
		start = end
		end = len(results)
		if start == end {
			break
		}
	}

	result := 0
	for _, val := range results {
		result += val
	}

	return result
}
