package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := readCrabPositions(utils.ReadFileToStringSlice(2021, "day07.txt")[0])

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func readCrabPositions(input string) []int {
	values := strings.Split(input, ",")
	positions := make([]int, 0, len(values))
	for _, value := range values {
		position, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		positions = append(positions, position)
	}
	sort.Ints(positions)
	return positions
}

func part1(input []int) int {
	median := input[int(math.Round(float64(len(input))/2.0))]

	total := 0
	for _, value := range input {
		total += utils.Abs(value - median)
	}
	return total
}

func calculateStep(from int, to int) int {
	counter := 0
	for i := utils.Abs(from - to); i > 0; i-- {
		counter += i
	}
	return counter
}

func part2(input []int) int {
	sum := 0
	for _, value := range input {
		sum += value
	}
	average := float64(sum) / float64(len(input))

	average1 := int(math.Floor(average))
	average2 := int(math.Ceil(average))

	fuel1 := 0
	fuel2 := 0
	for _, value := range input {
		fuel1 += calculateStep(value, average1)
		fuel2 += calculateStep(value, average2)
	}

	if fuel1 < fuel2 {
		return fuel1
	}
	return fuel2
}
