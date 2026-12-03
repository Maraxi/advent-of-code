package day03

import (
	_ "embed"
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

func shared(input string) (int, int) {
	lines := make([]string, 0)
	for line := range strings.SplitSeq(input, "\n") {
		lines = append(lines, line)
	}

	width := len(lines[0])
	height := len(lines)

	orthoTotal := 0
	total := 0

	for i := range width - 1 {
		for j := range height - 1 {
			if lines[j][i] == '#' {
				remainX := min(width-i, height-j)
				for k := 1; k < remainX; k++ {
					remainY := min(height-j-k, i+1)
					for l := range remainY {
						if lines[j+l][i+k] == '#' && lines[j+k][i-l] == '#' && lines[j+l+k][i+k-l] == '#' {
							total++
							if l == 0 {
								orthoTotal++
							}
						}
					}
				}
			}
		}
	}

	return orthoTotal, total
}
