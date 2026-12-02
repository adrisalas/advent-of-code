package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2021, "day01.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	numbers := toNumbers(input)
	count := 0
	previous := numbers[0]

	for _, number := range numbers {
		if number > previous {
			count++
		}
		previous = number
	}
	return count
}

func part2(input []string) int {
	numbers := toNumbers(input)
	window := []int{numbers[0], numbers[1], numbers[3]}
	previous := sum(window)
	count := 0

	for i := 3; i < len(numbers); i++ {
		window = window[1:]
		window = append(window, numbers[i])
		value := sum(window)
		if value > previous {
			count++
		}
		previous = value
	}
	return count
}

func toNumbers(input []string) []int {
	numbers := make([]int, 0, len(input))
	for _, line := range input {
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}
	return numbers
}

func sum(numbers []int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}
