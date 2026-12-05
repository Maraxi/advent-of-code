package day05

import (
	_ "embed"
	"fmt"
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
	mapper.Add(0)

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

type op uint8

const (
	opInvalid op = iota
	opAppend
	opMul
	opDiv
	opOct
	opBksp
	opReplace
)

type button struct {
	op   op
	num1 int
	num2 int
}

func (b *button) press(arg int) int {
	switch b.op {
	case opAppend:
		if arg >= b.num2 {
			return arg
		}
		return 10*arg + b.num1
	case opMul:
		if arg > b.num2 {
			return arg
		}
		return b.num1 * arg
	case opDiv:
		return (arg * b.num2) >> 16
	case opBksp:
		return arg / 10
	case opOct:
		if arg > 0o7777 {
			return arg
		}
		return arg&0o7 +
			((arg>>3)&0o7)*10 +
			((arg>>6)&0o7)*100 +
			((arg>>9)&0o7)*1000
	case opReplace:
		if arg == 0 && b.num1 == 0 {
			return b.num2
		}

		if arg%10 == b.num1 {
			arg += b.num2
		}
		if arg >= 10 && uint(arg%100-10*b.num1) < 10 {
			arg += 10 * b.num2
		}
		if arg >= 100 && uint(arg%1000-100*b.num1) < 100 {
			arg += 100 * b.num2
		}
		if arg >= 1000 && uint(arg-1000*b.num1) < 1000 {
			arg += 1000 * b.num2
		}

		return arg
	}
	return arg
}

func parse(input string) []button {
	buttons := make([]button, 0)

	for word := range strings.SplitSeq(input, " ") {
		var btn button

		switch len(word) {
		case 3:
			num := int(word[1] - '0')
			btn = button{op: opAppend, num1: num, num2: N / 10}
		case 4:
			switch word[1] {
			case '*':
				num := int(word[2] - '0')
				cutoff := (N - 1) / num
				btn = button{op: opMul, num1: num, num2: cutoff}
			case '/':
				num := int(word[2] - '0')
				inverse := (1<<16)/num + 1
				btn = button{op: opDiv, num1: num, num2: inverse}
			}
		case 5:
			if word == "[oct]" {
				btn = button{op: opOct}
			}
		case 6:
			switch {
			case word == "[bksp]":
				btn = button{op: opBksp}
			case word[2:4] == "->":
				btn = button{op: opReplace, num1: int(word[1] - '0'), num2: int(word[4] - word[1])}
			}
		}
		if btn.op == opInvalid {
			fmt.Println("unknown button", word)
		}
		buttons = append(buttons, btn)
	}
	return buttons
}
