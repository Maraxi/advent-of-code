package day07

import (
	_ "embed"
	"testing"
)

const example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "example", input: example, want: "10185,13797"},
		{name: "actual", input: input, want: "18916,12073"},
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
		{name: "example", input: example, want: 35332647},
		{name: "actual", input: input, want: 37974037},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark07Part1(b *testing.B) {
	for b.Loop() {
		part1(input)
	}
}

func Benchmark07Part2(b *testing.B) {
	for b.Loop() {
		part2(input)
	}
}
