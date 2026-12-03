# Installation

From the current directory run:

    nix develop ./nix#go

# Running
## All days results and summary

    go run ./cmd

## Tests

Single day:

    go test ./day01

Single part of a day:

    go test -run=part2 ./day01

All days:

    go test ./...

## Benchmarks

Benchmarks from a day:

    go test -bench=. -benchmem -count 5 ./day01 | tee /tmp/aoc-go-benchmarks; benchstat /tmp/aoc-go-benchmarks

## Profiling

Generate a profile

    go test -bench=BenchmarkShared$ -benchtime=10s -cpuprofile /tmp/aoc-go-cpu.out ./day01

Analysing a day:

    go tool pprof -top /tmp/aoc-go-cpu.out

Per-line listing:

    go tool pprof -list 'shared' /tmp/aoc-go-cpu.out

Interactive view:

    go tool pprof -http=:8080 /tmp/aoc-go-cpu.out
