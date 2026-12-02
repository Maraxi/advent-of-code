package day01

import (
	_ "embed"
	"math"
)

//go:embed input.txt
var input string

func Solve() (int, int) {
	return shared(input)
}

func shared(input string) (int, int) {
	counts := [1000]int8{}

	n := 0
	for i := range len(input) {
		if c := input[i]; c != '\n' {
			n = n*10 + int(c-'0')
		} else {
			counts[n]++
			n = 0
		}
	}

	type entry struct {
		count int8
		value int
	}

	const items = 3

	most := [items]entry{}
	least := [items]entry{}
	for i := range least {
		least[i].count = math.MinInt8
	}

	for word, count := range counts {
		if count == 0 {
			continue
		}

		if count > most[0].count {
			i := 0
			for i+1 < items && count > most[i+1].count {
				most[i] = most[i+1]
				i++
			}
			most[i] = entry{count: count, value: word}
		}

		if -count > least[0].count {
			i := 0
			for i+1 < items && -count > least[i+1].count {
				least[i] = least[i+1]
				i++
			}
			least[i] = entry{count: -count, value: word}
		}
	}

	return most[0].value * most[1].value * most[2].value,
		least[0].value * least[1].value * least[2].value
}
