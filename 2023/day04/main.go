package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day04.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	total := 0
	for _, line := range input {
		if line == "" {
			continue
		}

		matches := countMatches(line)
		if matches > 0 {
			total += 1 << (matches - 1)
		}
	}
	return total
}

func part2(input []string) int64 {
	lines := make([]string, 0, len(input))
	for _, line := range input {
		if line != "" {
			lines = append(lines, line)
		}
	}

	copies := make(map[int]int64)
	for i := 1; i <= len(lines); i++ {
		copies[i] = 1
	}

	for _, line := range lines {
		cardNumber := extractCardNumber(line)
		matches := countMatches(line)
		howManyTimes := copies[cardNumber]

		for i := 1; i <= matches; i++ {
			cardID := cardNumber + i
			if cardID < len(lines)+1 {
				copies[cardID] += howManyTimes
			}
		}
	}

	var total int64
	for _, count := range copies {
		total += count
	}
	return total
}

func countMatches(line string) int {
	parts := strings.Split(line, ":")
	numbers := strings.Split(parts[1], "|")

	winningNumbers := make(map[int]struct{})
	for _, field := range strings.Fields(numbers[0]) {
		number, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		winningNumbers[number] = struct{}{}
	}

	matches := 0
	for _, field := range strings.Fields(numbers[1]) {
		number, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		if _, ok := winningNumbers[number]; ok {
			matches++
		}
	}
	return matches
}

func extractCardNumber(line string) int {
	card := strings.Split(line, ":")[0]
	value := strings.Split(card, "Card ")[1]
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		panic(err)
	}
	return number
}
