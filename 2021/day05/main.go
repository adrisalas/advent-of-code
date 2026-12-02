package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type point struct {
	x int
	y int
}

type line struct {
	pointA point
	pointB point
}

func main() {
	input := utils.ReadFileToStringSlice(2021, "day05.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	points := make(map[point]int)
	lines := readLines(input)

	for _, line := range lines {
		for _, point := range toPointsPart1(line) {
			points[point]++
		}
	}

	return countOverlaps(points)
}

func readLines(input []string) []line {
	lines := make([]line, 0, len(input))
	for _, l := range input {
		if l == "" {
			continue
		}
		points := strings.Split(l, " -> ")
		left := strings.Split(points[0], ",")
		begin := point{
			x: toInt(left[0]),
			y: toInt(left[1]),
		}
		right := strings.Split(points[1], ",")
		end := point{
			x: toInt(right[0]),
			y: toInt(right[1]),
		}
		lines = append(lines, line{pointA: begin, pointB: end})
	}
	return lines
}

func toPointsPart1(line line) []point {
	begin := line.pointB
	if line.pointA.x < line.pointB.x || line.pointA.y < line.pointB.y {
		begin = line.pointA
	}

	end := line.pointA
	if line.pointA == begin {
		end = line.pointB
	}

	var points []point
	if begin.x == end.x {
		for i := begin.y; i <= end.y; i++ {
			points = append(points, point{x: begin.x, y: i})
		}
	} else if begin.y == end.y {
		for i := begin.x; i <= end.x; i++ {
			points = append(points, point{x: i, y: begin.y})
		}
	}

	return points
}

func part2(input []string) int {
	points := make(map[point]int)
	lines := readLines(input)

	for _, line := range lines {
		for _, point := range toPointsPart2(line) {
			points[point]++
		}
	}

	return countOverlaps(points)
}

func toPointsPart2(line line) []point {
	begin := line.pointB
	if line.pointA.x < line.pointB.x || line.pointA.y < line.pointB.y {
		begin = line.pointA
	}

	end := line.pointA
	if line.pointA == begin {
		end = line.pointB
	}

	var points []point
	if begin.x == end.x {
		for i := begin.y; i <= end.y; i++ {
			points = append(points, point{x: begin.x, y: i})
		}
	} else if begin.y == end.y {
		for i := begin.x; i <= end.x; i++ {
			points = append(points, point{x: i, y: begin.y})
		}
	} else {
		begin = line.pointB
		if line.pointA.x < line.pointB.x {
			begin = line.pointA
		}

		end = line.pointA
		if line.pointA == begin {
			end = line.pointB
		}

		if needsToGoUp(begin, end) {
			for i := 0; i <= end.x-begin.x; i++ {
				points = append(points, point{x: begin.x + i, y: begin.y - i})
			}
		} else {
			for i := 0; i <= end.x-begin.x; i++ {
				points = append(points, point{x: begin.x + i, y: begin.y + i})
			}
		}
	}

	return points
}

func needsToGoUp(begin point, end point) bool {
	return begin.y > end.y
}

func countOverlaps(points map[point]int) int {
	count := 0
	for _, occurrences := range points {
		if occurrences > 1 {
			count++
		}
	}
	return count
}

func toInt(value string) int {
	number, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	return number
}
