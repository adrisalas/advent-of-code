package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	text := utils.ReadFileToStringSlice(2026, "day03.txt")
	area := make([][]rune, len(text))
	for i, line := range text {
		area[i] = []rune(line)
	}

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(area))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(area))
	utils.PrintTimeTook(start)
}

func part1(area [][]rune) int {
	height := len(area)
	width := 0
	for _, row := range area {
		if len(row) > width {
			width = len(row)
		}
	}

	maxSide := min(height, width) - 1
	count := 0
	for row := range area {
		for column := range area[row] {
			if !isTreeAt(area, row, column) {
				continue
			}

			for side := 1; side <= maxSide; side++ {
				if isTreeAt(area, row, column+side) &&
					isTreeAt(area, row+side, column) &&
					isTreeAt(area, row+side, column+side) {
					count++
				}
			}
		}
	}
	return count
}

func isTreeAt(area [][]rune, row, column int) bool {
	return row >= 0 && row < len(area) &&
		column >= 0 && column < len(area[row]) &&
		area[row][column] == '#'
}

func part2(area [][]rune) int {
	height := len(area)
	width := 0
	for _, row := range area {
		if len(row) > width {
			width = len(row)
		}
	}

	maxSide := min(height, width) - 1
	count := 0
	for row := range area {
		for column := range area[row] {
			if !isTreeAt(area, row, column) {
				continue
			}

			for rowDelta := 0; rowDelta <= maxSide; rowDelta++ {
				for columnDelta := 1; columnDelta <= maxSide; columnDelta++ {
					if isTreeAt(area, row+rowDelta, column+columnDelta) &&
						isTreeAt(area, row+columnDelta, column-rowDelta) &&
						isTreeAt(area, row+rowDelta+columnDelta, column+columnDelta-rowDelta) {
						count++
					}
				}
			}
		}
	}
	return count
}
