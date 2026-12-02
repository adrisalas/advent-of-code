package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const (
	up = iota
	down
	left
	right
)

type contraptionCell struct {
	value     byte
	energized [4]bool
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day16.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	contraption := buildContraption(input)
	energize(contraption, 0, 0, right)
	return countEnergized(contraption)
}

func part2(input []string) int {
	maxEnergized := 0

	for column := 0; column < len(input[0]); column++ {
		contraption := buildContraption(input)
		energize(contraption, 0, column, down)
		maxEnergized = max(maxEnergized, countEnergized(contraption))

		contraption = buildContraption(input)
		energize(contraption, len(input)-1, column, up)
		maxEnergized = max(maxEnergized, countEnergized(contraption))
	}

	for row := 0; row < len(input); row++ {
		contraption := buildContraption(input)
		energize(contraption, row, 0, right)
		maxEnergized = max(maxEnergized, countEnergized(contraption))

		contraption = buildContraption(input)
		energize(contraption, row, len(input[0])-1, left)
		maxEnergized = max(maxEnergized, countEnergized(contraption))
	}

	return maxEnergized
}

func buildContraption(input []string) [][]contraptionCell {
	contraption := make([][]contraptionCell, len(input))
	for row, line := range input {
		contraption[row] = make([]contraptionCell, len(line))
		for column := 0; column < len(line); column++ {
			contraption[row][column] = contraptionCell{value: line[column]}
		}
	}
	return contraption
}

func energize(contraption [][]contraptionCell, row int, column int, direction int) {
	if row < 0 || column < 0 || row >= len(contraption) || column >= len(contraption[row]) {
		return
	}

	if contraption[row][column].energized[direction] {
		return
	}
	contraption[row][column].energized[direction] = true

	for _, reflectedBeam := range reflect(contraption[row][column].value, direction) {
		nextRow, nextColumn := move(row, column, reflectedBeam)
		energize(contraption, nextRow, nextColumn, reflectedBeam)
	}
}

func reflect(value byte, direction int) []int {
	switch value {
	case '.':
		return []int{direction}
	case '-':
		if direction == up || direction == down {
			return []int{left, right}
		}
		return []int{direction}
	case '|':
		if direction == left || direction == right {
			return []int{up, down}
		}
		return []int{direction}
	case '/':
		switch direction {
		case up:
			return []int{right}
		case down:
			return []int{left}
		case left:
			return []int{down}
		default:
			return []int{up}
		}
	case '\\':
		switch direction {
		case up:
			return []int{left}
		case down:
			return []int{right}
		case left:
			return []int{up}
		default:
			return []int{down}
		}
	default:
		panic("Invalid value")
	}
}

func move(row int, column int, direction int) (int, int) {
	switch direction {
	case up:
		return row - 1, column
	case down:
		return row + 1, column
	case left:
		return row, column - 1
	default:
		return row, column + 1
	}
}

func countEnergized(contraption [][]contraptionCell) int {
	total := 0
	for _, row := range contraption {
		for _, cell := range row {
			energized := false
			for _, direction := range cell.energized {
				if direction {
					energized = true
					break
				}
			}
			if energized {
				total++
			}
		}
	}
	return total
}
