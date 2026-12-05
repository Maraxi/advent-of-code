package day05

import (
	_ "embed"
	"testing"
)

const example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example", input: example, want: 4268},
		{name: "actual", input: input, want: 27797},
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
		want  int
	}{
		{name: "example", input: example, want: 35332647},
		{name: "actual", input: input, want: 37974037},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := shared(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark05(b *testing.B) {
	for b.Loop() {
		shared(input)
	}
}

// func Benchmark05improv(b *testing.B) {
// 	for b.Loop() {
// 		shared(input)
// 	}
// }
