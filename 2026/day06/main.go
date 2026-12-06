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

func Solve() (int, string) {
	return part1(input), part2(input)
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

func part1(input string) int {
	positions, width := makeMap(input)
	return positions[(1+width)*(width/2)]
}

func part2(input string) string {
	positions, width := makeMap(input)
	p1 := slices.Index(positions, 1)
	x1, y1 := p1%width, p1/width
	p2 := slices.Index(positions, 2)
	x2, y2 := p2%width, p2/width
	p3 := slices.Index(positions, 3)
	x3, y3 := p3%width, p3/width
	p4 := slices.Index(positions, 7)
	x4, y4 := p4%width, p4/width
	p5 := slices.Index(positions, 2026)
	x5, y5 := p5%width, p5/width

	dx := max(x1-x3, x3-x1)
	if dx == 5 {
		x1, y1 = y1, x1
		x2, y2 = y2, x2
		x3, y3 = y3, x3
		x4, y4 = y4, x4
		x5, y5 = y5, x5
	}

	if x1 > x3 {
		x1 = -x1
		x2 = -x2
		x3 = -x3
		x4 = -x4
		x5 = -x5
	}
	if y1 > y3 {
		y1 = -y1
		y2 = -y2
		y3 = -y3
		y4 = -y4
		y5 = -y5
	}
	offsetX, offsetY := 47-x1, 30-y1
	x1 += offsetX
	y1 += offsetY
	x2 += offsetX
	y2 += offsetY
	x3 += offsetX
	y3 += offsetY
	x4 += offsetX
	y4 += offsetY
	x5 += offsetX
	y5 += offsetY

	fmt.Println(dx)
	fmt.Println(width)
	fmt.Println(1, x1, y1)
	fmt.Println(2, x2, y2)
	fmt.Println(3, x3, y3)
	fmt.Println(7, x4, y4)
	fmt.Println("x", x5, y5)

	return fmt.Sprintf("%d,%d", x5, y5)
}
