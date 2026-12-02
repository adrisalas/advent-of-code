package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day06.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	times := strings.Fields(strings.Split(input[0], ":")[1])
	distances := strings.Fields(strings.Split(input[1], ":")[1])

	result := 1
	for i, value := range times {
		maxTime, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		objective, err := strconv.Atoi(distances[i])
		if err != nil {
			panic(err)
		}

		count := 0
		for time := 0; time <= maxTime; time++ {
			distance := (maxTime - time) * time
			if distance > objective {
				count++
			}
		}
		result *= count
	}
	return result
}

func part2(input []string) int {
	maxTime := parseJoinedNumber(strings.Split(input[0], ":")[1])
	objective := parseJoinedNumber(strings.Split(input[1], ":")[1])

	count := 0
	for time := int64(0); time <= maxTime; time++ {
		distance := (maxTime - time) * time
		if distance > objective {
			count++
		}
	}
	return count
}

func parseJoinedNumber(value string) int64 {
	joined := strings.Join(strings.Fields(value), "")
	number, err := strconv.ParseInt(joined, 10, 64)
	if err != nil {
		panic(err)
	}
	return number
}
