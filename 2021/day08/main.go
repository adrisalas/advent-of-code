package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var segmentsToDigits = map[string]int{
	"abcefg":  0,
	"cf":      1,
	"acdeg":   2,
	"acdfg":   3,
	"bcdf":    4,
	"abdfg":   5,
	"abdefg":  6,
	"acf":     7,
	"abcdefg": 8,
	"abcdfg":  9,
}

func main() {
	input := utils.ReadFileToStringSlice(2021, "day08.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	count := 0
	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, " | ")
		outputs := strings.Split(parts[len(parts)-1], " ")

		for _, digit := range outputs {
			if len(digit) == 2 || len(digit) == 4 || len(digit) == 3 || len(digit) == 7 {
				count++
			}
		}
	}
	return count
}

func part2(input []string) int {
	total := 0
	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, " | ")
		signals := strings.Split(parts[0], " ")
		outputs := strings.Split(parts[len(parts)-1], " ")

		total += translateConfiguration(signals, outputs)
	}
	return total
}

func translateConfiguration(signals []string, outputs []string) int {
	cables := []rune{'a', 'b', 'c', 'd', 'e', 'f', 'g'}
	decoder := getDecoder(cables, signals)

	var decoded strings.Builder
	for _, encodedCables := range outputs {
		decodedCables := mapSignal(encodedCables, decoder)
		digit, ok := segmentsToDigits[decodedCables]
		if !ok {
			panic("Unable to decode signal")
		}
		decoded.WriteString(strconv.Itoa(digit))
	}

	value, err := strconv.Atoi(decoded.String())
	if err != nil {
		panic(err)
	}
	return value
}

func getDecoder(cables []rune, signals []string) map[rune]rune {
	permutation := make([]rune, 0, len(cables))
	used := make(map[rune]bool, len(cables))
	var decoder map[rune]rune

	var search func() bool

	search = func() bool {
		if len(permutation) == len(cables) {
			candidate := make(map[rune]rune, len(cables))
			for index, cable := range cables {
				candidate[cable] = permutation[index]
			}

			for _, signal := range signals {
				if _, ok := segmentsToDigits[mapSignal(signal, candidate)]; !ok {
					return false
				}
			}

			decoder = candidate
			return true
		}

		for _, cable := range cables {
			if used[cable] {
				continue
			}

			used[cable] = true
			permutation = append(permutation, cable)

			if search() {
				return true
			}

			permutation = permutation[:len(permutation)-1]
			used[cable] = false
		}

		return false
	}

	search()
	return decoder
}

func mapSignal(signal string, decoder map[rune]rune) string {
	mapped := make([]rune, 0, len(signal))
	for _, cable := range signal {
		mapped = append(mapped, decoder[cable])
	}
	sort.Slice(mapped, func(i int, j int) bool {
		return mapped[i] < mapped[j]
	})
	return string(mapped)
}
