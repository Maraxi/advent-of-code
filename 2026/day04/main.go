package day04

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var input string

func Solve() (int, int) {
	return part1(input), part2(input)
}

func part1(input string) int {
	total := 0

	for line := range strings.Lines(input) {
		// fmt.Print(line)

	loop:
		for mod := 1; mod <= len(line); mod++ {
			buffer := [10]byte{}
			for i := range len(buffer) {
				buffer[i] = ' '
			}

		inner:
			for i := range len(line) {
				char := line[i]
				switch char {
				case '\n':
					// fmt.Println(mod, buffer)
					// fmt.Println(string(buffer[:]), mod)
					// fmt.Println("####")
					total += mod
					break loop
				case 'r', 'o', 'y', 'g', 'b', 'v':
					pos := i % mod
					// fmt.Printf("%v %c %c\n", mod, char, buffer[pos])
					switch buffer[pos] {
					case 0, ' ':
						buffer[pos] = char
					case char:
					default:
						break inner
					}
				default:
					// fmt.Printf("%c", char)
				}
			}
		}
	}

	return total
}

func part2(input string) int {
	total := 0

	line := strings.ReplaceAll(input, "\n", "")
	line += "\n"

	// fmt.Print(line)

loop:
	for mod := 1; mod <= len(line); mod++ {
		buffer := [2000]byte{}
		for i := range len(buffer) {
			buffer[i] = ' '
		}

	inner:
		for i := range len(line) {
			char := line[i]
			switch char {
			case '\n':
				// fmt.Println(mod, buffer)
				// fmt.Println(string(buffer[:]), mod)
				// fmt.Println("####")
				total += mod
				break loop
			case 'r', 'o', 'y', 'g', 'b', 'v':
				pos := i % mod
				// fmt.Printf("%v %c %c\n", mod, char, buffer[pos])
				switch buffer[pos] {
				case 0, ' ':
					buffer[pos] = char
				case char:
				default:
					break inner
				}
			default:
				// fmt.Printf("%c", char)
			}
		}
	}

	return total
}
