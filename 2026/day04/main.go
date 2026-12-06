package day04

import (
	_ "embed"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

//go:embed input.txt
var input string

func Solve() (any, any) {
	return part1(input), part2(input)
}

func try(problem string, mod int, buffer []byte) bool {
	clear(buffer)
	for i := range len(problem) {
		char := problem[i]
		switch char {
		case 'r', 'o', 'y', 'g', 'b', 'v':
			pos := i % mod
			switch buffer[pos] {
			case 0:
				buffer[pos] = char
			case char:
			default:
				return false
			}
		}
	}
	return true
}

func part1(input string) int {
	lines := slices.Collect(strings.Lines(input))
	var index atomic.Int64
	var total atomic.Int64

	workers := runtime.NumCPU()
	var wg sync.WaitGroup

	for range workers {
		wg.Go(func() {
			local := 0
			for {
				idx := int(index.Add(1)) - 1
				if idx >= len(lines) {
					break
				}
				line := lines[idx]

				buffer := [10]byte{}
				slice := buffer[:]

				for mod := 1; mod <= len(line); mod++ {
					if try(line, mod, slice) {
						local += mod
						break
					}
				}
			}
			total.Add(int64(local))
		})
	}
	wg.Wait()
	return int(total.Load())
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

	// fmt.Println(len(line), total)

	return total
}
