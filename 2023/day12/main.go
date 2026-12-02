package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type springsState struct {
	springs string
	numbers string
}

var memo = make(map[springsState]int64)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day12.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int64 {
	var total int64
	for _, line := range input {
		if line == "" {
			continue
		}
		parts := strings.Split(line, " ")
		total += countSolutions(parts[0], parseNumbers(parts[1]))
	}
	return total
}

func part2(input []string) int64 {
	var total int64
	for _, line := range input {
		if line == "" {
			continue
		}
		parts := strings.Split(line, " ")

		springs := strings.TrimSuffix(strings.Repeat(parts[0]+"?", 5), "?")
		numbers := parseNumbers(strings.TrimSuffix(strings.Repeat(parts[1]+",", 5), ","))

		total += countSolutions(springs, numbers)
	}
	return total
}

func parseNumbers(value string) []int {
	fields := strings.Split(value, ",")
	numbers := make([]int, 0, len(fields))
	for _, field := range fields {
		if field == "" {
			continue
		}
		number, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}
	return numbers
}

func countSolutions(springs string, numbers []int) int64 {
	if len(numbers) == 0 {
		if strings.Contains(springs, "#") {
			return 0
		}
		return 1
	}
	if springs == "" {
		return 0
	}

	state := springsState{springs: springs, numbers: encodeNumbers(numbers)}
	if result, ok := memo[state]; ok {
		return result
	}

	var count int64

	if springs[0] != '#' {
		count += countSolutions(springs[1:], numbers)
	}
	if canStartWithAGroupOfBrokenSprings(springs, numbers[0]) {
		rest := ""
		if len(springs) > numbers[0] {
			rest = springs[numbers[0]+1:]
		}
		count += countSolutions(rest, numbers[1:])
	}

	memo[state] = count
	return count
}

func canStartWithAGroupOfBrokenSprings(springs string, length int) bool {
	enoughSize := len(springs) >= length
	if !enoughSize {
		return false
	}

	hasNoHealthySprings := !strings.Contains(springs[:length], ".")
	hasSameSize := length == len(springs)
	nextSpringIsNotBroken := hasSameSize || springs[length] != '#'

	return hasNoHealthySprings && nextSpringIsNotBroken
}

func encodeNumbers(numbers []int) string {
	var builder strings.Builder
	for _, number := range numbers {
		builder.WriteString(strconv.Itoa(number))
		builder.WriteByte(',')
	}
	return builder.String()
}
