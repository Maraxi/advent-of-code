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

type state struct {
	seen     [N]uint8
	results  [N + 1]uint32
	position int
}

func (s *state) visit(val uint32, position int) int {
	s.results[position] = val
	isNew := 1 ^ s.seen[val]
	s.seen[val] = 1
	return position + int(isNew)
}

func shared(input string) (int, int) {
	buttons := parse(input)

	current := &state{}
	current.seen[0] = 1
	current.position = 1

	start := 0
	end := 1

	var result1 int
	var alreadySummed int

	for c := 0; ; c++ {
		if c == 3 {
			result1 = sum(current.results[:current.position])
			alreadySummed = current.position
		}
		frontier := current.results[start:end]
		for j := range len(buttons) {
			buttons[j].pressMany(current, frontier)
		}
		start = end
		end = current.position
		if start == end {
			break
		}
	}

	result2 := result1 + sum(current.results[alreadySummed:end])
	return result1, result2
}

func sum(slice []uint32) int {
	var result uint32
	for _, val := range slice {
		result += val
	}
	return int(result)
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
	op    op
	num1  uint32
	num2  uint32
	table *replaceTable
}

func (b *button) pressMany(current *state, frontier []uint32) {
	position := current.position

	switch b.op {
	case opAppend:
		for _, arg := range frontier {
			if arg >= b.num2 {
				continue
			}
			position = current.visit(10*arg+b.num1, position)
		}
	case opMul:
		for _, arg := range frontier {
			if arg > b.num2 {
				continue
			}
			position = current.visit(b.num1*arg, position)
		}
	case opDiv:
		for _, arg := range frontier {
			position = current.visit((arg*b.num2)>>18, position)
		}
	case opBksp:
		for _, arg := range frontier {
			position = current.visit(arg/10, position)
		}
	case opOct:
		for _, arg := range frontier {
			if arg > 0o7777 {
				continue
			}
			position = current.visit(arg&0o7+
				((arg>>3)&0o7)*10+
				((arg>>6)&0o7)*100+
				((arg>>9)&0o7)*1000, position)
		}
	case opReplace:
		table := b.table
		for _, arg := range frontier {
			hi := arg / 100
			lo := arg - hi*100
			position = current.visit(table.head[hi]+table.tail[min(hi, 1)][lo], position)
		}
	}

	current.position = position
}

func parse(input string) []button {
	buttons := make([]button, 0, 10)

	for word := range strings.SplitSeq(input, " ") {
		var btn button

		switch len(word) {
		case 3:
			num := uint32(word[1] - '0')
			btn = button{op: opAppend, num1: num, num2: N / 10}
		case 4:
			switch word[1] {
			case '*':
				num := uint32(word[2] - '0')
				cutoff := (N - 1) / num
				btn = button{op: opMul, num1: num, num2: cutoff}
			case '/':
				num := uint32(word[2] - '0')
				inverse := (1<<18)/num + 1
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
				btn = button{op: opReplace, table: newReplaceTable(uint32(word[1]-'0'), uint32(word[4]-'0'))}
			}
		}
		if btn.op == opInvalid {
			fmt.Println("unknown button", word)
		}
		buttons = append(buttons, btn)
	}
	return buttons
}

type replaceTable struct {
	head [100]uint32
	tail [2][100]uint32
}

func newReplaceTable(from, to uint32) *replaceTable {
	rep := func(d uint32) uint32 {
		if d == from {
			return to
		}
		return d
	}
	full := func(x uint32) uint32 { return rep(x/10)*10 + rep(x%10) }
	lead := func(x uint32) uint32 { // x without its leading zeros
		if x < 10 {
			return rep(x)
		}
		return full(x)
	}

	t := &replaceTable{}
	for x := range uint32(100) {
		t.tail[0][x] = lead(x) // used when arg < 100
		t.tail[1][x] = full(x) // used when arg >= 100
		if x != 0 {
			t.head[x] = lead(x) * 100
		}
	}
	return t
}
