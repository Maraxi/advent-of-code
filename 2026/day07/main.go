package day07

import (
	"cmp"
	_ "embed"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func Solve() (any, any) {
	return shared(input)
}

func shared(input string) (string, string) {
	ids, matrix := parseMatrix(input)
	shovel, x := eliminateMatrix(&ids, matrix)

	result1 := fmt.Sprint(shovel.bx.RatString(), ",", shovel.by.RatString())
	if x != nil {
		return result1, fmt.Sprint(x.bx.RatString(), ",", x.by.RatString())
	}
	return result1, ""
}

const N = 1000

type ids struct {
	nodes [N]string
	count int16
}

func (i *ids) add(node string) int16 {
	index := i.index(node)
	if index == -1 {
		i.nodes[i.count] = node
		index = i.count
		i.count++
	}
	return index
}

func (i *ids) index(node string) int16 {
	return int16(slices.Index(i.nodes[:i.count], node))
}

type entry struct {
	col  int16
	coef *big.Rat
}

type row struct {
	e      []entry
	bx, by *big.Rat
}

func (r *row) normalize() {
	f := new(big.Rat).Inv(r.e[0].coef)
	if f == big.NewRat(1, 1) {
		return
	}

	r.bx.Mul(r.bx, f)
	r.by.Mul(r.by, f)
	for i, en := range r.e {
		r.e[i].coef.Mul(en.coef, f)
	}
}

func (r *row) reduce(pivot *row) {
	col := pivot.e[0].col
	var f *big.Rat
	for _, e := range r.e {
		if e.col == col {
			f = new(big.Rat).Neg(e.coef)
			break
		}
	}
	if f == nil {
		panic("not reduce-able")
	}

	entries := make([]entry, 0, len(r.e)*len(pivot.e)-2)
	tmp := new(big.Rat)
	i, j := 0, 0
	for i < len(r.e) || j < len(pivot.e) {
		switch {
		case j == len(pivot.e) || (i < len(r.e) && r.e[i].col < pivot.e[j].col):
			entries = append(entries, r.e[i])
			i++
		case i == len(r.e) || (j < len(pivot.e) && r.e[i].col > pivot.e[j].col):
			entries = append(entries, entry{
				col:  pivot.e[j].col,
				coef: new(big.Rat).Mul(f, pivot.e[j].coef),
			})
			j++
		default:
			sum := new(big.Rat).Add(r.e[i].coef, tmp.Mul(f, pivot.e[j].coef))
			if sum.Sign() != 0 {
				entries = append(entries, entry{r.e[i].col, sum})
			}
			i++
			j++
		}
	}
	r.e = entries
	r.bx.Add(r.bx, new(big.Rat).Mul(f, pivot.bx))
	r.by.Add(r.by, new(big.Rat).Mul(f, pivot.by))
}

func parseMatrix(input string) (ids, []row) {
	ids := ids{}
	var matrix []row

	for line := range strings.Lines(input) {
		line = strings.TrimRight(line, "\n")

		parts := strings.Split(line, " is ")
		node := parts[0]
		nodeID := ids.add(node)

		row := row{}

		remain := parts[1]
		switch {
		case strings.HasPrefix(remain, "at"):
			row.e = append(row.e, entry{nodeID, big.NewRat(1, 1)})

			coords := strings.Split(remain[3:], ",")
			x, _ := strconv.ParseInt(coords[0], 10, 64)
			y, _ := strconv.ParseInt(coords[1], 10, 64)
			row.bx = big.NewRat(x, 1)
			row.by = big.NewRat(y, 1)
		case strings.HasPrefix(remain, "between"):
			parts := strings.Split(remain[8:], " and ")
			leftID := ids.add(parts[0])
			rightID := ids.add(parts[1])
			row.e = append(row.e, entry{leftID, big.NewRat(1, 1)})
			row.e = append(row.e, entry{nodeID, big.NewRat(-2, 1)})
			row.e = append(row.e, entry{rightID, big.NewRat(1, 1)})
			slices.SortFunc(row.e, func(a, b entry) int { return cmp.Compare(a.col, b.col) })

			row.bx = big.NewRat(0, 1)
			row.by = big.NewRat(0, 1)
		default:
			parts := strings.Split(remain, " from ")
			refID := ids.add(parts[1])
			row.e = append(row.e, entry{nodeID, big.NewRat(1, 1)})
			row.e = append(row.e, entry{refID, big.NewRat(-1, 1)})
			slices.SortFunc(row.e, func(a, b entry) int { return cmp.Compare(a.col, b.col) })

			coords := strings.Split(parts[0], ",")
			x, _ := strconv.ParseInt(coords[0], 10, 64)
			y, _ := strconv.ParseInt(coords[1], 10, 64)
			row.bx = big.NewRat(x, 1)
			row.by = big.NewRat(y, 1)
		}

		matrix = append(matrix, row)
	}
	return ids, matrix
}

func eliminateMatrix(ids *ids, matrix []row) (*row, *row) {
	pivots := [N]*row{}

	for _, row := range matrix {
		for len(row.e) > 0 {
			col := row.e[0].col
			if pivots[col] == nil {
				row.normalize()
				pivots[col] = &row
				break
			}
			row.reduce(pivots[col])
		}
	}

	nodes := []int16{ids.index("SHOVEL"), ids.index("X")}
	for _, node := range nodes {
		if node == -1 {
			continue
		}
		row := pivots[node]
		for len(row.e) > 1 {
			col := row.e[1].col
			row.reduce(pivots[col])
		}
	}
	if nodes[1] == -1 {
		return pivots[nodes[0]], nil
	}
	return pivots[nodes[0]], pivots[nodes[1]]
}
