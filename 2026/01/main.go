package main

import (
	_ "embed"
	"flag"
	"fmt"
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

	if part != 2 {
		result := part1(input)
		fmt.Println("part 1 result: ", result)
	}
	if part != 1 {
		result := part2(input)
		fmt.Println("part 2 result: ", result)
	}
}

func shared(input string) {}

func part1(input string) int {
	counts := make(map[int]int)
	for word := range strings.SplitSeq(input, "\n") {
		num, err := strconv.Atoi(word)
		if err != nil {
			panic(err)
		}
		counts[num]++
	}

	bestCounts := [3]int{}
	bestValues := [3]int{}

	for word, count := range counts {
		for i := range 3 {
			if count > bestCounts[i] {
				copy(bestCounts[i+1:], bestCounts[i:2])
				bestCounts[i] = count
				copy(bestValues[i+1:], bestValues[i:2])
				bestValues[i] = word
				break
			}
		}
	}

	product := 1
	for _, value := range bestValues {
		product *= value
	}

	return product
}

func part2(input string) int {
	counts := make(map[string]int)

	for word := range strings.SplitSeq(input, "\n") {
		counts[word]++
	}

	bestCounts := [3]int{1000000, 1000000, 1000000}
	bestValues := [3]string{}

	for word, count := range counts {
		for i := range 3 {
			if count < bestCounts[i] {
				copy(bestCounts[i+1:], bestCounts[i:2])
				bestCounts[i] = count
				copy(bestValues[i+1:], bestValues[i:2])
				bestValues[i] = word
				break
			}
		}
	}

	product := 1
	for _, value := range bestValues {
		val, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		product *= val
	}

	return product
}
