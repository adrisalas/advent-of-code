package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type pipe struct {
	row      int
	column   int
	value    byte
	previous *pipe
	distance int
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day10.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	_, visited := walkLoop(input)

	maxDistance := 0
	for _, node := range visited {
		if node.distance > maxDistance {
			maxDistance = node.distance
		}
	}
	return maxDistance
}

func part2(input []string) int {
	start, visited := walkLoop(input)

	realSymbolOfStart := getCharOfStart(input, start)

	total := 0
	for row, line := range input {
		line = strings.ReplaceAll(line, "S", string(realSymbolOfStart))

		var stack []byte
		insideLoop := false
		count := 0

		for column := 0; column < len(line); column++ {
			value := line[column]
			isLoopPipe := containsPipeWithPosition(visited, row, column)

			if isLoopPipe {
				switch {
				case value == '|':
					insideLoop = !insideLoop
				case value == 'F' || value == 'L':
					stack = append(stack, value)
				case value == '7':
					previous := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if previous == 'L' {
						insideLoop = !insideLoop
					}
				case value == 'J':
					previous := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if previous == 'F' {
						insideLoop = !insideLoop
					}
				}
			}

			if isLoopPipe {
				continue
			}
			if insideLoop {
				count++
			}
		}

		total += count
	}

	return total
}

func walkLoop(input []string) (pipe, []pipe) {
	start := findStartingPosition(input)
	visited := []pipe{start}
	toVisit := findPipesConnectedToStart(input, start)

	for len(toVisit) > 0 {
		node := toVisit[0]
		toVisit = toVisit[1:]

		visited = append(visited, node)

		newNode := findPipeConnectedTo(input, node)
		if newNode != nil &&
			!containsPipeWithPosition(visited, newNode.row, newNode.column) &&
			!containsPipeWithPosition(toVisit, newNode.row, newNode.column) {
			toVisit = append(toVisit, *newNode)
		}
	}

	return start, visited
}

func findStartingPosition(input []string) pipe {
	for row, line := range input {
		for column := 0; column < len(line); column++ {
			if line[column] == 'S' {
				return pipe{row: row, column: column, value: 'S'}
			}
		}
	}
	panic("Not found")
}

func findPipesConnectedToStart(input []string, start pipe) []pipe {
	var values []pipe

	if charAtNorth := getElementAt(input, start.row-1, start.column); isLookingSouth(charAtNorth) {
		values = append(values, pipe{row: start.row - 1, column: start.column, value: charAtNorth, previous: &start, distance: 1})
	}

	if charAtSouth := getElementAt(input, start.row+1, start.column); isLookingNorth(charAtSouth) {
		values = append(values, pipe{row: start.row + 1, column: start.column, value: charAtSouth, previous: &start, distance: 1})
	}

	if charAtWest := getElementAt(input, start.row, start.column-1); isLookingEast(charAtWest) {
		values = append(values, pipe{row: start.row, column: start.column - 1, value: charAtWest, previous: &start, distance: 1})
	}

	if charAtEast := getElementAt(input, start.row, start.column+1); isLookingWest(charAtEast) {
		values = append(values, pipe{row: start.row, column: start.column + 1, value: charAtEast, previous: &start, distance: 1})
	}

	return values
}

func findPipeConnectedTo(input []string, current pipe) *pipe {
	if current.previous == nil {
		panic("This method does not allow the starting pipe")
	}

	previous := current.previous

	row := current.row
	switch current.value {
	case '|':
		if previous.row == current.row-1 {
			row = current.row + 1
		} else {
			row = current.row - 1
		}
	case 'L', 'J':
		if previous.row == current.row {
			row = current.row - 1
		}
	case 'F', '7':
		if previous.row == current.row {
			row = current.row + 1
		}
	}

	column := current.column
	switch current.value {
	case '-':
		if previous.column == current.column-1 {
			column = current.column + 1
		} else {
			column = current.column - 1
		}
	case 'J', '7':
		if previous.column == current.column {
			column = current.column - 1
		}
	case 'L', 'F':
		if previous.column == current.column {
			column = current.column + 1
		}
	}

	value := getElementAt(input, row, column)
	if value == '.' {
		return nil
	}
	return &pipe{row: row, column: column, value: value, previous: &current, distance: current.distance + 1}
}

func isLookingSouth(value byte) bool {
	return value == '|' || value == '7' || value == 'F'
}

func isLookingNorth(value byte) bool {
	return value == '|' || value == 'L' || value == 'J'
}

func isLookingWest(value byte) bool {
	return value == '-' || value == 'J' || value == '7'
}

func isLookingEast(value byte) bool {
	return value == '-' || value == 'L' || value == 'F'
}

func getElementAt(input []string, row int, column int) byte {
	if row < 0 || row >= len(input) || column < 0 || column >= len(input[0]) {
		return '.'
	}
	return input[row][column]
}

func containsPipeWithPosition(pipes []pipe, row int, column int) bool {
	for _, p := range pipes {
		if p.row == row && p.column == column {
			return true
		}
	}
	return false
}

func getCharOfStart(input []string, start pipe) byte {
	north := isLookingSouth(getElementAt(input, start.row-1, start.column))
	south := isLookingNorth(getElementAt(input, start.row+1, start.column))
	west := isLookingEast(getElementAt(input, start.row, start.column-1))
	east := isLookingWest(getElementAt(input, start.row, start.column+1))

	switch {
	case north && south:
		return '|'
	case north && east:
		return 'L'
	case north && west:
		return 'J'
	case south && west:
		return '7'
	case south && east:
		return 'F'
	default:
		return '-'
	}
}
