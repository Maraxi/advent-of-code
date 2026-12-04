package day04

import (
	_ "embed"
	"testing"
)

const example = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???
`

const example2 = `rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r
`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example, want: 16},
		{name: "actual", input: input, want: 8039},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example2, want: 16},
		{name: "actual", input: input, want: 1765},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark04Part1(b *testing.B) {
	for b.Loop() {
		part1(input)
	}
}

func Benchmark04Part2(b *testing.B) {
	for b.Loop() {
		part2(input)
	}
}
