package main

import (
	"aoc/2026/day01"
	"aoc/2026/day02"
	"aoc/2026/day03"
	"aoc/2026/day04"
	"aoc/2026/day05"
	"aoc/2026/day06"
	"aoc/2026/day07"
	"aoc/2026/day08"
	"fmt"
	"time"
)

func main() {
	solutions := [...]func() (any, any){
		day01.Solve,
		day02.Solve,
		day03.Solve,
		day04.Solve,
		day05.Solve,
		day06.Solve,
		day07.Solve,
		day08.Solve,
	}

	type result struct {
		day    int
		s1, s2 any
		time   time.Duration
	}
	results := [len(solutions)]result{}

	start := time.Now()
	for i, solution := range solutions {
		dayStart := time.Now()
		s1, s2 := solution()
		results[i] = result{day: i + 1, s1: s1, s2: s2, time: time.Since(dayStart)}
	}
	totalTime := time.Since(start)

	for _, res := range results {
		fmt.Printf(
			"Day %02d - part 1: %-20v part 2: %-20v time: %v\n",
			res.day, res.s1, res.s2, res.time)
	}

	fmt.Println("Total runtime:", totalTime)
}
