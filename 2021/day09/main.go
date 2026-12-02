package main

import (
	"fmt"
	"sort"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const maxHeight = 9

type point struct {
	row        int
	column     int
	value      int
	basinCount int
}

func (p *point) increaseBasinCountToLowestPoint(graph grid) {
	if p.value == maxHeight {
		return
	}

	maxRows := len(graph)
	maxColumns := len(graph[0])

	if p.row > 0 && p.value > graph[p.row-1][p.column].value {
		graph[p.row-1][p.column].increaseBasinCountToLowestPoint(graph)
	} else if p.row < maxRows-1 && p.value > graph[p.row+1][p.column].value {
		graph[p.row+1][p.column].increaseBasinCountToLowestPoint(graph)
	} else if p.column > 0 && p.value > graph[p.row][p.column-1].value {
		graph[p.row][p.column-1].increaseBasinCountToLowestPoint(graph)
	} else if p.column < maxColumns-1 && p.value > graph[p.row][p.column+1].value {
		graph[p.row][p.column+1].increaseBasinCountToLowestPoint(graph)
	} else {
		p.basinCount++
	}
}

type grid [][]point

func (g grid) isMinHeight(row int, column int) bool {
	maxRows := len(g)
	maxColumns := len(g[0])

	value := g[row][column].value

	if value == maxHeight {
		return false
	}

	if row > 0 && value > g[row-1][column].value {
		return false
	}

	if row < maxRows-1 && value > g[row+1][column].value {
		return false
	}

	if column > 0 && value > g[row][column-1].value {
		return false
	}

	if column < maxColumns-1 && value > g[row][column+1].value {
		return false
	}

	return true
}

func main() {
	input := utils.ReadFileToStringSlice(2021, "day09.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	graph := buildGraph(input)

	total := 0
	for row := range graph {
		for column := range graph[row] {
			if graph.isMinHeight(row, column) {
				total += graph[row][column].value + 1
			}
		}
	}
	return total
}

func part2(input []string) int {
	graph := buildGraph(input)

	for row := range graph {
		for column := range graph[row] {
			graph[row][column].increaseBasinCountToLowestPoint(graph)
		}
	}

	var basinCounts []int
	for row := range graph {
		for column := range graph[row] {
			if graph.isMinHeight(row, column) {
				basinCounts = append(basinCounts, graph[row][column].basinCount)
			}
		}
	}

	sort.Sort(sort.Reverse(sort.IntSlice(basinCounts)))

	result := 1
	for i := 0; i < 3 && i < len(basinCounts); i++ {
		result *= basinCounts[i]
	}
	return result
}

func buildGraph(input []string) grid {
	var graph grid
	for _, line := range input {
		if line == "" {
			continue
		}

		row := len(graph)
		points := make([]point, 0, len(line))
		for column, cell := range line {
			points = append(points, point{
				row:    row,
				column: column,
				value:  int(cell - '0'),
			})
		}
		graph = append(graph, points)
	}
	return graph
}
