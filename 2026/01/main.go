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
	if len(input) == 0 {
		panic("empty input.txt file")
	}
}

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2. Pass any other int for both")
	flag.Parse()

	if part != 1 {
		result := part1(input)
		fmt.Println("part 1 result: ", result)
	}
	part1(input)
}

func part1(input string) int {
	// fmt.Println(input)
	counts := make(map[string]int)

	slice := strings.Split(input, "\n")

	for _, word := range slice {
		counts[word]++
	}

	// fmt.Printf("%v\n", counts)

	bestCounts := [3]int{}
	bestValues := [3]string{}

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
		// fmt.Println(word, count)
	}
	// fmt.Println(bestCounts, bestValues)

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

func part2(input string) int {
	// fmt.Println(input)
	counts := make(map[string]int)

	slice := strings.Split(input, "\n")

	for _, word := range slice {
		counts[word]++
	}

	// fmt.Printf("%v\n", counts)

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
		// fmt.Println(word, count)
	}
	// fmt.Println(bestCounts, bestValues)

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
