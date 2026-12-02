package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type digDirection struct {
	row    int64
	column int64
}

type hole struct {
	direction digDirection
	meters    int64
}

var colorMap = map[byte]digDirection{
	'U': {-1, 0},
	'3': {-1, 0},
	'D': {1, 0},
	'1': {1, 0},
	'L': {0, -1},
	'2': {0, -1},
	'R': {0, 1},
	'0': {0, 1},
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day18.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int64 {
	var holes []hole
	for _, line := range input {
		if line == "" {
			continue
		}
		holes = append(holes, getHole(line, false))
	}
	return cubicMetersOfLava(holes)
}

func part2(input []string) int64 {
	var holes []hole
	for _, line := range input {
		if line == "" {
			continue
		}
		holes = append(holes, getHole(line, true))
	}
	return cubicMetersOfLava(holes)
}

func getHole(line string, useColor bool) hole {
	parts := strings.Split(line, " ")
	if useColor {
		color := parts[2]
		meters, err := strconv.ParseInt(color[2:7], 16, 64)
		if err != nil {
			panic(err)
		}
		return hole{direction: colorMap[color[7]], meters: meters}
	}

	meters, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		panic(err)
	}
	return hole{direction: colorMap[parts[0][0]], meters: meters}
}

func cubicMetersOfLava(holes []hole) int64 {
	const firstHole int64 = 1
	borderArea := borderArea(holes)
	interiorArea := shoelaceFormula(holes)
	return firstHole + borderArea + interiorArea
}

func borderArea(holes []hole) int64 {
	var total int64
	for _, hole := range holes {
		total += hole.meters
	}
	return total
}

func shoelaceFormula(holes []hole) int64 {
	vertices := []digDirection{{0, 0}}

	for _, hole := range holes {
		last := vertices[len(vertices)-1]
		vertices = append(vertices, digDirection{
			row:    hole.direction.row*hole.meters + last.row,
			column: hole.direction.column*hole.meters + last.column,
		})
	}

	var shoelaceSum int64
	for i := range vertices {
		point1 := vertices[i]
		point2 := vertices[(i+1)%len(vertices)]
		shoelaceSum += point1.column*point2.row - point1.row*point2.column
	}

	return (shoelaceSum / 2) - (borderArea(holes) / 2)
}
