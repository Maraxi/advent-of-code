package main

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed sample.txt
var example string

func init() {
	example = strings.TrimRight(example, "\n")
}

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example, want: 186276},
		{name: "actual", input: input, want: 329571312},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part1(shared(tt.input)); got != tt.want {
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
		{name: "example", input: example, want: 193050},
		{name: "actual", input: input, want: 158870400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := part2(shared(tt.input)); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		part1(shared(input))
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		part2(shared(input))
	}
}
