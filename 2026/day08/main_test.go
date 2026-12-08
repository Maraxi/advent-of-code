package day08

import (
	_ "embed"
	"testing"
)

const example = `Seed: abcde
Password start: 60
Password length: 8`

func Test_part1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "example", input: example, want: "dceacbed"},
		{name: "actual", input: input, want: "stnqtjcnqfwjcnsn"},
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
		{name: "example", input: example, want: "edebcaac"},
		{name: "actual", input: input, want: "stfwncjtqstfwjcq"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := shared(tt.input); got != tt.want {
				t.Errorf("part2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Benchmark08(b *testing.B) {
	for b.Loop() {
		shared(input)
	}
}
