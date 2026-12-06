package day03

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var input string

func Solve() (any, any) {
	return shared(input)
}

func shared(input string) (int, int) {
	w := uint16(strings.IndexByte(input, '\n'))
	stride := w + 1
	h := uint16((len(input) + 1)) / stride

	const tree = byte('#')

	trees := make([]uint16, 0, len(input)/15)
	next := make([]uint16, len(input)+1)

	var i, x uint16 = 0, 0
	for ; i < uint16(len(input)); i++ {
		next[i] = uint16(len(trees))
		switch input[i] {
		case '\n':
			x = 0
		case tree:
			trees = append(trees, x)
			x++
		default:
			x++
		}
	}

	orthoTotal := 0
	sqewTotal := 0

	for y1 := range h {
		rowStart := y1 * stride
		rowEnd := rowStart + stride

		lo := next[rowStart]
		hi := next[rowEnd]

		for i := lo; i < hi; i++ {
			x1 := trees[i]
			id1 := rowStart + x1

			for j := i + 1; j < hi; j++ {
				x2 := trees[j]

				offsetX := x2 - x1
				if y1+offsetX >= h {
					break
				}

				shift := stride * offsetX
				if input[id1+shift] == tree && input[rowStart+x2+shift] == tree {
					orthoTotal++
				}
			}

			for y2 := y1 + 1; y2 < min(h, x1+y1+1); y2++ {
				offsetY := y2 - y1
				base := y2 * stride
				lo2 := next[base+x1+1]
				hi2 := next[base+stride]
				for id2 := lo2; id2 < hi2; id2++ {
					x2 := trees[id2]

					offsetX := x2 - x1
					if y2+offsetX >= h {
						break
					}

					shift := stride*offsetX - offsetY
					if input[id1+shift] == tree && input[base+x2+shift] == tree {
						sqewTotal++
					}
				}
			}
		}
	}

	return orthoTotal, orthoTotal + sqewTotal
}
