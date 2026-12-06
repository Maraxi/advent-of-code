package day06

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func Solve() (any, any) {
	return shared(input)
}

func shared(input string) (int, string) {
	positions, width := makeMap(input)
	result1 := positions[(1+width)*(width/2)]

	return result1, alignGrid(positions, width)
}

func alignGrid(positions []int, width int) string {
	var pTarget, xPos1, yPos1, xPos2 int
	if width < 16 { // example
		pTarget = slices.Index(positions, 7)

		xPos1 = 11
		yPos1 = 20
		xPos2 = 10
		// yPos2 = 22
	} else {
		pTarget = slices.Index(positions, 2026)

		xPos1 = 47
		yPos1 = 30
		xPos2 = 29
		// yPos2 =  59
	}
	xt, yt := pTarget%width, pTarget/width

	p1 := slices.Index(positions, 1)
	x1, y1 := p1%width, p1/width
	p2 := slices.Index(positions, 2)
	x2, y2 := p2%width, p2/width

	diffX := xPos1 - xPos2
	dx := max(x1-x2, x2-x1)
	if dx != diffX { // switch axes
		x1, y1 = y1, x1
		x2, y2 = y2, x2
		xt, yt = yt, xt
	}

	if x1 < x2 { // flip about y-axis
		x1 = -x1
		xt = -xt
	}
	if y1 > y2 { // flip about x-axis
		y1 = -y1
		yt = -yt
	}
	xt += xPos1 - x1
	yt += yPos1 - y1

	return fmt.Sprintf("%d,%d", xt, yt)
}

func makeMap(input string) ([]int, int) {
	connections := make(map[int][]int)
	for line := range strings.Lines(input) {
		left := 0
		right := 0
		seenMid := false

		for i := range len(line) {
			char := line[i]
			switch {
			case '0' <= char && char <= '9':
				if seenMid {
					right = 10*right + int(char-'0')
				} else {
					left = 10*left + int(char-'0')
				}
			case char == '-':
				seenMid = true
			case char == ',':
				connections[left] = append(connections[left], right)
				connections[right] = append(connections[right], left)
				right = 0
			}
		}
		connections[left] = append(connections[left], right)
		connections[right] = append(connections[right], left)
	}

	width := int(math.Sqrt(float64(len(connections))))

	corners := make([]int, 0, 4)
	edges := make([]int, 0, 4*(width-2))

	for i := range connections {
		switch len(connections[i]) {
		case 2:
			corners = append(corners, i)
		case 3:
			edges = append(edges, i)
		}
	}

	seen := make(Set)
	positions := make([]int, len(connections))

	node := corners[0]
	positions[0] = node
	seen.Add(node)

	right := connections[node][0]
	down := connections[node][1]
	for i := 1; i < width; i++ {
		positions[i] = right
		positions[i*width] = down

		seen.Add(right)
		seen.Add(down)

		for _, val := range connections[right] {
			if seen.Has(val) {
				continue
			}
			if slices.Index(corners, val) != -1 || slices.Index(edges, val) != -1 {
				right = val
				break
			}
		}
		for _, val := range connections[down] {
			if seen.Has(val) {
				continue
			}
			if slices.Index(corners, val) != -1 || slices.Index(edges, val) != -1 {
				down = val
				break
			}
		}
	}
	for row := width; row < len(connections); row += width {
		for col := 1; col < width; col++ {
			pos := row + col
			node := intersect(connections[positions[pos-1]], connections[positions[pos-width]], &seen)
			positions[row+col] = node
		}
	}
	return positions, width
}

type Set map[int]struct{}

func (s *Set) Add(node int) {
	(*s)[node] = struct{}{}
}

func (s *Set) Has(node int) bool {
	_, ok := (*s)[node]
	return ok
}

func intersect(left, right []int, seen *Set) int {
	for _, l := range left {
		if slices.Index(right, l) != -1 {
			if !seen.Has(l) {
				seen.Add(l)
				return l
			}
		}
	}
	return -1
}
