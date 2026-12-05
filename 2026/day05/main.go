package day05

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

func Solve() (int, int) {
	return shared(input)
}

const N = 10000

type Set struct {
	words [(N + 63) / 64]uint64
	sum   int
}

func (s *Set) Add(i int)      { s.words[i>>6] |= 1 << (i & 63); s.sum += i }
func (s *Set) Has(i int) bool { return s.words[i>>6]&(1<<(i&63)) != 0 }
func (s *Set) Sum() int       { return s.sum }

func shared(input string) (int, int) {
	buttons := parse(input)

	mapper := &Set{}

	results := make([]int, 0, N)
	results = append(results, 0)

	start := 0
	end := 1

	var result1 int
	for c := 0; ; c++ {
		if c == 3 {
			result1 = mapper.Sum()
		}
		for i := start; i < end; i++ {
			val := results[i]
			for j := range len(buttons) {
				newVal := buttons[j].press(val)
				if !mapper.Has(newVal) {
					results = append(results, newVal)
					mapper.Add(newVal)
				}
			}
		}
		start = end
		end = len(results)
		if start == end {
			break
		}
	}

	return result1, mapper.Sum()
}

type button struct{ press func(int) int }

func parse(input string) []button {
	buttons := make([]button, 0)

	for word := range strings.SplitSeq(input, " ") {
		button := button{}
		switch len(word) {
		case 3:
			num := int(word[1] - '0')
			button.press = func(arg int) int {
				if arg >= 1000 {
					return arg
				}
				return 10*arg + num
			}
		case 4:
			switch word[1] {
			case '*':
				num := int(word[2] - '0')
				button.press = func(arg int) int {
					newVal := arg * num
					if newVal >= 10000 {
						return arg
					}
					return newVal
				}
			case '/':
				num := int(word[2] - '0')
				button.press = func(arg int) int { return arg / num }
			default:
				fmt.Println("unknown button", word)
			}
		case 5:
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
		case 6:
			switch {
			case word == "[bksp]":
				button.press = func(arg int) int { return arg / 10 }
			case word[2:4] == "->":
				button.press = func(arg int) int {
					str := strconv.Itoa(arg)
					replaced := strings.ReplaceAll(str, word[1:2], word[4:5])
					res, _ := strconv.Atoi(replaced)
					return res
				}
			default:
				fmt.Println("unknown button", word)
			}
		default:
			fmt.Println("unknown button", word)
		}
		buttons = append(buttons, button)
	}
	return buttons
}
