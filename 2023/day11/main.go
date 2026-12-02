package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type galaxy struct {
	row    int64
	column int64
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day11.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int64 {
	galaxies := findGalaxies(expandGalaxy(input))
	return sumDistances(galaxies)
}

func part2(input []string) int64 {
	galaxies := findGalaxies(expandGalaxyLikeReallyReallyBig(input))
	return sumDistances(galaxies)
}

func sumDistances(galaxies []galaxy) int64 {
	var total int64
	for i := 0; i < len(galaxies); i++ {
		for j := i + 1; j < len(galaxies); j++ {
			total += distance(galaxies[i], galaxies[j])
		}
	}
	return total
}

func distance(a galaxy, b galaxy) int64 {
	return abs64(a.row-b.row) + abs64(a.column-b.column)
}

func abs64(value int64) int64 {
	if value < 0 {
		return -value
	}
	return value
}

func findGalaxies(expandedGalaxy []string) []galaxy {
	var galaxies []galaxy

	var millionsOfRows int64
	for row, line := range expandedGalaxy {
		if allSpaces(line) {
			millionsOfRows++
		}

		var millionsOfColumns int64
		for column := 0; column < len(line); column++ {
			if allColumnsAreSpaces(expandedGalaxy, column) {
				millionsOfColumns++
			}
			if line[column] == '#' {
				galaxies = append(galaxies, galaxy{
					row:    int64(row) + millionsOfRows*999_999,
					column: int64(column) + millionsOfColumns*999_999,
				})
			}
		}
	}
	return galaxies
}

func expandGalaxy(input []string) []string {
	expandedGalaxy := make([]string, 0, len(input))

	for _, row := range input {
		if row == "" {
			continue
		}
		expandedGalaxy = append(expandedGalaxy, row)
		if isEmptyRow(row) {
			expandedGalaxy = append(expandedGalaxy, row)
		}
	}

	for column := len(expandedGalaxy[0]) - 1; column >= 0; column-- {
		emptyColumn := true
		for _, row := range expandedGalaxy {
			if row[column] != '.' {
				emptyColumn = false
				break
			}
		}
		if !emptyColumn {
			continue
		}
		for row := range expandedGalaxy {
			expandedGalaxy[row] = expandedGalaxy[row][:column] + "." + expandedGalaxy[row][column:]
		}
	}
	return expandedGalaxy
}

// '.' is one distance, ' ' is one million distances.
func expandGalaxyLikeReallyReallyBig(input []string) []string {
	expandedGalaxy := make([]string, 0, len(input))

	for _, row := range input {
		if row == "" {
			continue
		}
		if isEmptyRow(row) {
			expandedGalaxy = append(expandedGalaxy, stringReplaceAll(row, '.', ' '))
		} else {
			expandedGalaxy = append(expandedGalaxy, row)
		}
	}

	grid := make([][]byte, len(expandedGalaxy))
	for i, row := range expandedGalaxy {
		grid[i] = []byte(row)
	}

	for column := len(grid[0]) - 1; column >= 0; column-- {
		emptyColumn := true
		for _, row := range grid {
			if row[column] != '.' && row[column] != ' ' {
				emptyColumn = false
				break
			}
		}
		if !emptyColumn {
			continue
		}
		for row := range grid {
			grid[row][column] = ' '
		}
	}

	result := make([]string, len(grid))
	for i, row := range grid {
		result[i] = string(row)
	}
	return result
}

func isEmptyRow(row string) bool {
	for i := 0; i < len(row); i++ {
		if row[i] != '.' {
			return false
		}
	}
	return true
}

func allSpaces(row string) bool {
	for i := 0; i < len(row); i++ {
		if row[i] != ' ' {
			return false
		}
	}
	return true
}

func allColumnsAreSpaces(galaxy []string, column int) bool {
	for _, row := range galaxy {
		if row[column] != ' ' {
			return false
		}
	}
	return true
}

func stringReplaceAll(value string, from byte, to byte) string {
	bytes := []byte(value)
	for i, current := range bytes {
		if current == from {
			bytes[i] = to
		}
	}
	return string(bytes)
}
