package main

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/adrisalas/advent-of-code/golang/utils"
)

func main() {
	numbers := utils.ReadFileToIntSlice(2026, "day01.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(numbers))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(numbers))
	utils.PrintTimeTook(start)
}

func part1(numbers []int) int {
	counters := make(map[int]int)
	for _, n := range numbers {
		counters[n]++
	}

	frequencies := make([]frequency, 0, len(counters))
	for number, count := range counters {
		frequencies = append(frequencies, frequency{number, count})
	}
	slices.SortFunc(frequencies, func(f1, f2 frequency) int {
		if c := cmp.Compare(f2.count, f1.count); c != 0 {
			return c
		}
		return cmp.Compare(f2.number, f1.number)
	})

	result := frequencies[0].number
	result *= frequencies[1].number
	result *= frequencies[2].number

	return result
}

type frequency struct {
	number int
	count  int
}

func part2(numbers []int) int {
	counters := make(map[int]int)
	for _, n := range numbers {
		counters[n]++
	}

	frequencies := make([]frequency, 0, len(counters))
	for number, count := range counters {
		frequencies = append(frequencies, frequency{number, count})
	}
	slices.SortFunc(frequencies, func(f1, f2 frequency) int {
		if c := cmp.Compare(f2.count, f1.count); c != 0 {
			return c
		}
		return cmp.Compare(f2.number, f1.number)
	})

	result := frequencies[len(frequencies)-1].number
	result *= frequencies[len(frequencies)-2].number
	result *= frequencies[len(frequencies)-3].number

	return result
}
