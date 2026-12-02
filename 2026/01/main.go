package main

import (
	_ "embed"
	"flag"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimRight(input, "\n")
}

func main() {
	var part int
	flag.IntVar(&part, "part", 0, "part 1 or 2. Pass any other int for both")
	flag.Parse()

	// fmt.Println(input)
	intermediate := shared(input)

	if part != 2 {
		result := part1(intermediate)
		fmt.Println("part 1 result: ", result)
	}
	if part != 1 {
		result := part2(intermediate)
		fmt.Println("part 2 result: ", result)
	}
}

func shared(input string) [2]int {
	counts := [1000]int{}
	for word := range strings.SplitSeq(input, "\n") {
		num, _ := strconv.Atoi(word)
		counts[num]++
	}

	type entry struct{ count, value int }

	most := [3]entry{}
	least := [3]entry{}
	for i := range least {
		least[i].count = math.MinInt
	}

	for word, count := range counts {
		if count == 0 {
			continue
		}

		for i, e := range most {
			if count > e.count {
				copy(most[i+1:], most[i:])
				most[i] = entry{count: count, value: word}
				break
			}
		}

		for i, e := range least {
			if -count > e.count {
				copy(least[i+1:], least[i:])
				least[i] = entry{count: -count, value: word}
				break
			}
		}
	}

	return [2]int{
		most[0].value * most[1].value * most[2].value,
		least[0].value * least[1].value * least[2].value,
	}
}

func part1(input [2]int) int {
	return input[0]
}

func part2(input [2]int) int {
	return input[1]
}
