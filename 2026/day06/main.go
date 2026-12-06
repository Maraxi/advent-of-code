package day06

import (
	_ "embed"
	"fmt"
	"math"
	"slices"
)

//go:embed input.txt
var input string

func Solve() (any, any) {
	return shared(input)
}

func shared(input string) (int, string) {
	positions, width := makeMap(input)
	result1 := int(positions[(1+width)*(width/2)])

	return result1, alignGrid(positions, width)
}

func alignGrid(positions []uint16, width int) string {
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

func makeMap(input string) ([]uint16, int) {
	connections := [2027][4]uint16{}
	degrees := [2027]uint8{}

	var char byte
	var left, right uint16
	updateLeft := true
	for i := 0; i < len(input); i++ {
		char = input[i]
		switch char {
		case '-':
			updateLeft = false
		case ',':
			connections[left][degrees[left]] = right
			degrees[left]++
			connections[right][degrees[right]] = left
			degrees[right]++
			right = 0
		case '\n':
			connections[left][degrees[left]] = right
			degrees[left]++
			connections[right][degrees[right]] = left
			degrees[right]++
			left = 0
			right = 0
			updateLeft = true
		default:
			val := uint16(char - '0')
			if updateLeft {
				left = 10*left + val
			} else {
				right = 10*right + val
			}
		}
	}

	var length int
	var start uint16
	for i, deg := range degrees {
		if deg > 0 {
			length++
			if deg == 2 {
				start = uint16(i)
			}

		}
	}
	width := int(math.Sqrt(float64(length)))

	seen := make(Set)
	positions := make([]uint16, length)

	positions[0] = start
	seen.Add(start)

	right = connections[start][0]
	down := connections[start][1]
	for i := 1; i < width; i++ {
		positions[i] = right
		positions[i*width] = down

		seen.Add(right)
		seen.Add(down)

		for _, val := range connections[right] {
			if seen.Has(val) {
				continue
			}
			if degrees[val] < 4 {
				right = val
				break
			}
		}
		for _, val := range connections[down] {
			if seen.Has(val) {
				continue
			}
			if degrees[val] < 4 {
				down = val
				break
			}
		}
	}
	for row := width; row < length; row += width {
		for col := 1; col < width; col++ {
			pos := row + col

			left := positions[pos-1]
			above := positions[pos-width]
			node := intersect(connections[left][:degrees[left]], connections[above][:degrees[above]], &seen)
			positions[pos] = node
		}
	}
	return positions, width
}

type Set map[uint16]struct{}

func (s *Set) Add(node uint16) {
	(*s)[node] = struct{}{}
}

func (s *Set) Has(node uint16) bool {
	_, ok := (*s)[node]
	return ok
}

func intersect(left, right []uint16, seen *Set) uint16 {
	for _, l := range left {
		if slices.Index(right, l) != -1 {
			if !seen.Has(l) {
				seen.Add(l)
				return l
			}
		}
	}
	return math.MaxUint16
}
