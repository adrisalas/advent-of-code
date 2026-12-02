package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type gardenPoint struct {
	row    int
	column int
}

func main() {
	input := trimTrailingEmptyLines(utils.ReadFileToStringSlice(2023, "day21.txt"))

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func trimTrailingEmptyLines(input []string) []string {
	for len(input) > 0 && input[len(input)-1] == "" {
		input = input[:len(input)-1]
	}
	return input
}

func part1(input []string) int {
	return gardenPlotsReached(input, 64)
}

func part2(input []string) int64 {
	x0 := 65
	a0 := int64(gardenPlotsReached(input, x0))
	x1 := 65 + 131
	a1 := int64(gardenPlotsReached(input, x1))
	x2 := 65 + 131*2
	a2 := int64(gardenPlotsReached(input, x2))

	steps := int64(26501365)
	cycles := steps / 131

	return ((a2-a1)-(a1-a0))*(cycles*(cycles-1)/2) + (a1-a0)*cycles + a0
}

func gardenPlotsReached(input []string, steps int) int {
	start := getStartingPoint(input)
	reached := map[gardenPoint]struct{}{start: {}}

	for step := 0; step < steps; step++ {
		next := make(map[gardenPoint]struct{})
		for point := range reached {
			for _, neighbour := range neighbours(point) {
				row := positiveMod(neighbour.row, len(input))
				column := positiveMod(neighbour.column, len(input[0]))
				if input[row][column] != '#' {
					next[neighbour] = struct{}{}
				}
			}
		}
		reached = next
	}

	return len(reached)
}

func getStartingPoint(input []string) gardenPoint {
	for row, line := range input {
		for column := 0; column < len(line); column++ {
			if line[column] == 'S' {
				return gardenPoint{row: row, column: column}
			}
		}
	}
	panic("Starting point not found")
}

func neighbours(point gardenPoint) []gardenPoint {
	return []gardenPoint{
		{point.row - 1, point.column},
		{point.row + 1, point.column},
		{point.row, point.column - 1},
		{point.row, point.column + 1},
	}
}

func positiveMod(value int, modulus int) int {
	result := value % modulus
	if result < 0 {
		result += modulus
	}
	return result
}
