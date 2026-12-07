package day07

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func Solve() (int, int) {
	return 0, part2(input)
}

type kind uint8

const (
	unset kind = iota
	between
	offset
	invalid
)

type connection struct {
	kind        kind
	x, y        float64
	left, right string
	reference   string
	factor      float64
	resolved    bool
}

type position struct {
	x, y float64
}

func part1(input string) string {
	positions := make(map[string]position)
	connections := make(map[string][]connection)

	for line := range strings.Lines(input) {
		line = strings.TrimRight(line, "\n")

		parts := strings.Split(line, " is ")
		node := parts[0]
		remain := parts[1]

		switch {
		case strings.HasPrefix(remain, "at"):
			coords := strings.Split(remain[3:], ",")
			x, _ := strconv.ParseFloat(coords[0], 64)
			y, _ := strconv.ParseFloat(coords[1], 64)
			positions[node] = position{x: x, y: y}
		case strings.HasPrefix(remain, "between"):
			parts := strings.Split(remain[8:], " and ")
			connections[node] = append(connections[node], connection{kind: between, left: parts[0], right: parts[1]})
		default:
			parts := strings.Split(remain, " from ")
			coords := strings.Split(parts[0], ",")
			x, _ := strconv.ParseFloat(coords[0], 64)
			y, _ := strconv.ParseFloat(coords[1], 64)
			connections[node] = append(connections[node], connection{
				kind: offset, x: x, y: y, reference: parts[1], factor: 1,
			})
			connections[parts[1]] = append(connections[parts[1]], connection{
				kind: offset, x: -x, y: -y, reference: node, factor: 1,
			})
		}
	}
	// fmt.Println(positions)
	// fmt.Println(connections)

	for doneUpdate := true; doneUpdate; {
		doneUpdate = false
		for node, slice := range connections {
			for _, conn := range slice {
				if conn.resolved {
					continue
				}
				switch conn.kind {
				case between:
					selfPos, selfOk := positions[node]
					leftPos, leftOk := positions[conn.left]
					rightPos, rightOk := positions[conn.right]
					switch {
					case selfOk && leftOk && rightOk:
						conn.resolved = true
					case leftOk && rightOk:
						positions[node] = position{
							x: (leftPos.x + rightPos.x) / 2,
							y: (leftPos.y + rightPos.y) / 2,
						}
						conn.resolved = true
						doneUpdate = true
					case selfOk && rightOk:
						positions[conn.left] = position{
							x: 2*selfPos.x - rightPos.x,
							y: 2*selfPos.y - rightPos.y,
						}
						conn.resolved = true
						doneUpdate = true
					case selfOk && leftOk:
						positions[conn.right] = position{
							x: 2*selfPos.x - leftPos.x,
							y: 2*selfPos.y - leftPos.y,
						}
						conn.resolved = true
						doneUpdate = true
					}
					// valueL := connections[conn.left]
					// valueR := connections[conn.right]
					// switch {
					// case valueL.kind == fixed && valueR.kind == fixed:
					// 	connections[node] = position{
					// 		kind: fixed,
					// 		x:    (valueL.x + valueR.x) / 2,
					// 		y:    (valueL.y + valueR.y) / 2,
					// 	}
					// 	doneUpdate = true
					// case valueL.kind == fixed:
					// 	connections[node] = position{
					// 		kind:      offset,
					// 		x:         valueL.x / 2,
					// 		y:         valueL.y / 2,
					// 		reference: conn.right,
					// 		factor:    0.5,
					// 	}
					// 	doneUpdate = true
					// case valueR.kind == fixed:
					// 	connections[node] = position{
					// 		kind:      offset,
					// 		x:         valueR.x / 2,
					// 		y:         valueR.y / 2,
					// 		reference: conn.left,
					// 		factor:    0.5,
					// 	}
					// 	doneUpdate = true
					// }
				case offset:
					_, selfOk := positions[node]
					refPos, refOk := positions[conn.reference]
					switch {
					case selfOk:
						conn.resolved = true
					case refOk:
						positions[node] = position{
							x: refPos.x + conn.x,
							y: refPos.y + conn.y,
						}
						conn.resolved = true
						doneUpdate = true
					}

					// refNode := connections[conn.reference]
					// switch refNode.kind {
					// case fixed:
					// 	connections[node] = position{
					// 		kind: fixed,
					// 		x:    conn.x + conn.factor*refNode.x,
					// 		y:    conn.y + conn.factor*refNode.y,
					// 	}
					// 	doneUpdate = true
					// case offset:
					// 	newPos := position{
					// 		kind:      offset,
					// 		x:         conn.x + conn.factor*refNode.x,
					// 		y:         conn.y + conn.factor*refNode.y,
					// 		reference: refNode.reference,
					// 		factor:    conn.factor * refNode.factor,
					// 	}
					// 	if newPos.reference == node {
					// 		if newPos.factor == 1.0 {
					// 			connections[node] = position{kind: invalid}
					// 		} else {
					// 			factor := 1.0 / (1 - newPos.factor)
					// 			connections[node] = position{
					// 				kind: fixed,
					// 				x:    newPos.x * factor,
					// 				y:    newPos.y * factor,
					// 			}
					// 		}
					// 	} else {
					// 		connections[node] = newPos
					// 	}
					// 	doneUpdate = true
					// }
				}
			}
		}
	}
	// fmt.Println(connections)

	fmt.Println()
	fmt.Println("between")
	for i, conn := range connections {
		for _, pos := range conn {
			if !pos.resolved && pos.kind == between {
				fmt.Println(i, pos.left, pos.right)
			}
		}
	}
	fmt.Println()
	fmt.Println("offset")
	for i, conn := range connections {
		for _, pos := range conn {
			if !pos.resolved && pos.kind == offset {
				fmt.Println(i, pos.left, pos.right)
			}
		}
	}
	fmt.Println()
	fmt.Println("unset")
	for i, conn := range connections {
		for _, pos := range conn {
			if !pos.resolved && pos.kind == unset {
				fmt.Println(i, pos.left, pos.right)
			}
		}
	}
	fmt.Println()
	fmt.Println("invalid")
	for i, conn := range connections {
		for _, pos := range conn {
			if !pos.resolved && pos.kind == invalid {
				fmt.Println(i, pos.left, pos.right)
			}
		}
	}
	fmt.Println()

	queue := make([]string, 0, 50)
	queue = append(queue, "X")

	for i := 0; ; i++ {
		if i == len(queue) {
			break
		}
		node := queue[i]
		nodePos, ok := positions[node]
		if ok {
			fmt.Println(node, nodePos)
		} else {
			for _, conn := range connections[node] {
				fmt.Println(" ", node, conn)
				if conn.kind == offset {
					if !slices.Contains(queue, conn.reference) {
						queue = append(queue, conn.reference)
					}
				} else {
					if !slices.Contains(queue, conn.left) {
						queue = append(queue, conn.left)
					}
					if !slices.Contains(queue, conn.right) {
						queue = append(queue, conn.right)
					}
				}
			}
		}
	}

	xLoc, ok := positions["X"]
	fmt.Println(xLoc, ok)
	shovel, ok := positions["SHOVEL"]
	fmt.Println(shovel, ok)
	return fmt.Sprintf("%v,%v", shovel.x, shovel.y)
}

func part2(input string) int {
	return len(input)
}
