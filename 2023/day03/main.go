package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type enginePoint struct {
	row    int
	column int
	value  int
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day03.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	matrix := encapsulateMatrixWithDots(input)

	points := make(map[enginePoint]struct{})
	for rowIndex, row := range matrix {
		for columnIndex := 0; columnIndex < len(row); columnIndex++ {
			cell := row[columnIndex]
			if !isDigit(cell) && cell != '.' {
				for point := range findAdjacentPointsTo(matrix, rowIndex, columnIndex) {
					points[point] = struct{}{}
				}
			}
		}
	}

	total := 0
	for point := range points {
		total += point.value
	}
	return total
}

func part2(input []string) int {
	matrix := encapsulateMatrixWithDots(input)

	total := 0
	for rowIndex, row := range matrix {
		for columnIndex := 0; columnIndex < len(row); columnIndex++ {
			cell := row[columnIndex]
			if cell != '*' {
				continue
			}

			points := findAdjacentPointsTo(matrix, rowIndex, columnIndex)
			if len(points) != 2 {
				continue
			}

			product := 1
			for point := range points {
				product *= point.value
			}
			total += product
		}
	}
	return total
}

// The matrix is surrounded by dots so adjacent lookups never go out of bounds.
func encapsulateMatrixWithDots(matrix []string) []string {
	newLineSize := len(matrix[0]) + 2
	border := strings.Repeat(".", newLineSize)

	result := make([]string, 0, len(matrix)+2)
	result = append(result, border)
	for _, line := range matrix {
		result = append(result, "."+line+".")
	}
	result = append(result, border)
	return result
}

func findPointAt(matrix []string, row int, column int) *enginePoint {
	cell := matrix[row][column]
	if !isDigit(cell) {
		return nil
	}

	beginningColumn := column
	for isDigit(matrix[row][beginningColumn-1]) {
		beginningColumn--
	}

	endColumn := beginningColumn
	for endColumn < len(matrix[row]) && isDigit(matrix[row][endColumn]) {
		endColumn++
	}

	value, err := strconv.Atoi(matrix[row][beginningColumn:endColumn])
	if err != nil {
		panic(err)
	}

	return &enginePoint{row: row, column: beginningColumn, value: value}
}

func findAdjacentPointsTo(matrix []string, row int, column int) map[enginePoint]struct{} {
	points := make(map[enginePoint]struct{})

	addPoint := func(point *enginePoint) {
		if point != nil {
			points[*point] = struct{}{}
		}
	}

	addPoint(findPointAt(matrix, row, column-1))
	addPoint(findPointAt(matrix, row, column+1))

	if northPoint := findPointAt(matrix, row-1, column); northPoint != nil {
		addPoint(northPoint)
	} else {
		addPoint(findPointAt(matrix, row-1, column-1))
		addPoint(findPointAt(matrix, row-1, column+1))
	}

	if southPoint := findPointAt(matrix, row+1, column); southPoint != nil {
		addPoint(southPoint)
	} else {
		addPoint(findPointAt(matrix, row+1, column-1))
		addPoint(findPointAt(matrix, row+1, column+1))
	}

	return points
}

func isDigit(cell byte) bool {
	return cell >= '0' && cell <= '9'
}
