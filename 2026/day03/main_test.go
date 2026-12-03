package day03

import (
	"testing"
)

const example = `#.###
.##.#
##.##
.#.#.
.##.#`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example, want: 1},
		{name: "actual", input: input, want: 292},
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
		{name: "example", input: example, want: 5},
		{name: "actual", input: input, want: 1021},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark03Part1(b *testing.B) {
	for b.Loop() {
		part1(input)
	}
}

func Benchmark03Part2(b *testing.B) {
	for b.Loop() {
		part2(input)
	}
}
