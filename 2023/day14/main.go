package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const totalCycles int64 = 1_000_000_000

var cycleMemo = make(map[int][]string)

func main() {
	input := trimTrailingEmptyLines(utils.ReadFileToStringSlice(2023, "day14.txt"))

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
	return calculateLoad(tiltNorth(input))
}

func part2(input []string) int {
	rocks := input

	beforeCycle := make(map[int]struct{})
	beforeCycle[tiltHash(rocks)] = struct{}{}
	beforeCycleSize := int64(1)

	type cycleEntry struct {
		hash int
		load int
	}
	var memoEntries []cycleEntry

	for i := int64(0); i < totalCycles; i++ {
		rocks = cycle(rocks)

		hash := tiltHash(rocks)
		if _, ok := beforeCycle[hash]; !ok {
			beforeCycle[hash] = struct{}{}
			beforeCycleSize++
			continue
		}

		found := false
		for _, entry := range memoEntries {
			if entry.hash == hash {
				found = true
				break
			}
		}
		if !found {
			memoEntries = append(memoEntries, cycleEntry{hash: hash, load: calculateLoad(rocks)})
		} else {
			break
		}
	}

	index := (totalCycles - beforeCycleSize) % int64(len(memoEntries))
	return memoEntries[index].load
}

func cycle(rocks []string) []string {
	hash := tiltHash(rocks)
	if result, ok := cycleMemo[hash]; ok {
		return result
	}

	result := tiltEast(tiltSouth(tiltWest(tiltNorth(rocks))))
	cycleMemo[hash] = result
	return result
}

func calculateLoad(rocks []string) int {
	total := 0
	for row, line := range rocks {
		multiplier := len(rocks) - row
		for column := 0; column < len(line); column++ {
			if line[column] == 'O' {
				total += multiplier
			}
		}
	}
	return total
}

func tiltHash(rocks []string) int {
	rowLength := len(rocks[0])

	total := 0
	for row, line := range rocks {
		for column := 0; column < len(line); column++ {
			if line[column] == 'O' {
				total += (column + 1) + rowLength*row
			}
		}
	}
	return total
}

func tiltNorth(rocks []string) []string {
	grid := toBytes(rocks)
	rows := len(grid)
	columns := len(grid[0])

	for column := 0; column < columns; column++ {
		destination := 0
		for row := 0; row < rows; row++ {
			switch grid[row][column] {
			case '#':
				destination = row + 1
			case 'O':
				if row != destination {
					grid[destination][column] = 'O'
					grid[row][column] = '.'
				}
				destination++
			}
		}
	}
	return toStrings(grid)
}

func tiltSouth(rocks []string) []string {
	grid := toBytes(rocks)
	rows := len(grid)
	columns := len(grid[0])

	for column := 0; column < columns; column++ {
		destination := rows - 1
		for row := rows - 1; row >= 0; row-- {
			switch grid[row][column] {
			case '#':
				destination = row - 1
			case 'O':
				if row != destination {
					grid[destination][column] = 'O'
					grid[row][column] = '.'
				}
				destination--
			}
		}
	}
	return toStrings(grid)
}

func tiltWest(rocks []string) []string {
	grid := toBytes(rocks)
	rows := len(grid)
	columns := len(grid[0])

	for row := 0; row < rows; row++ {
		destination := 0
		for column := 0; column < columns; column++ {
			switch grid[row][column] {
			case '#':
				destination = column + 1
			case 'O':
				if column != destination {
					grid[row][destination] = 'O'
					grid[row][column] = '.'
				}
				destination++
			}
		}
	}
	return toStrings(grid)
}

func tiltEast(rocks []string) []string {
	grid := toBytes(rocks)
	rows := len(grid)
	columns := len(grid[0])

	for row := 0; row < rows; row++ {
		destination := columns - 1
		for column := columns - 1; column >= 0; column-- {
			switch grid[row][column] {
			case '#':
				destination = column - 1
			case 'O':
				if column != destination {
					grid[row][destination] = 'O'
					grid[row][column] = '.'
				}
				destination--
			}
		}
	}
	return toStrings(grid)
}

func toBytes(rocks []string) [][]byte {
	grid := make([][]byte, len(rocks))
	for i, line := range rocks {
		grid[i] = []byte(line)
	}
	return grid
}

func toStrings(grid [][]byte) []string {
	result := make([]string, len(grid))
	for i, row := range grid {
		result[i] = string(row)
	}
	return result
}
