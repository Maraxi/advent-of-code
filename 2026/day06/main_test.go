package day06

import (
	_ "embed"
	"testing"
)

const example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example, want: 6},
		{name: "actual", input: input, want: 827},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := shared(tt.input); got != tt.want {
				t.Errorf("part1() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "example", input: example, want: "12,22"},
		{name: "actual", input: input, want: "43,36"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := shared(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark06(b *testing.B) {
	for b.Loop() {
		shared(input)
	}
}
