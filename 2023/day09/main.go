package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day09.txt")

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
		total += predictionLastNumber(toIntList(line))
	}
	return total
}

func part2(input []string) int64 {
	var total int64
	for _, line := range input {
		if line == "" {
			continue
		}
		total += predictionFirstNumber(toIntList(line))
	}
	return total
}

func toIntList(line string) []int {
	fields := strings.Fields(line)
	values := make([]int, 0, len(fields))
	for _, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		values = append(values, value)
	}
	return values
}

func predictionLastNumber(history []int) int64 {
	stack := [][]int{history}

	for !allZero(stack[len(stack)-1]) {
		stack = append(stack, differences(stack[len(stack)-1]))
	}

	var prediction int64
	for len(stack) > 0 {
		increment := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		prediction += int64(increment[len(increment)-1])
	}
	return prediction
}

func predictionFirstNumber(history []int) int64 {
	stack := [][]int{history}

	for !allZero(stack[len(stack)-1]) {
		stack = append(stack, differences(stack[len(stack)-1]))
	}

	var prediction int64
	for len(stack) > 0 {
		increment := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		prediction = int64(increment[0]) - prediction
	}
	return prediction
}

func differences(sequence []int) []int {
	result := make([]int, 0, len(sequence)-1)
	for i := 1; i < len(sequence); i++ {
		result = append(result, sequence[i]-sequence[i-1])
	}
	return result
}

func allZero(sequence []int) bool {
	for _, value := range sequence {
		if value != 0 {
			return false
		}
	}
	return true
}
