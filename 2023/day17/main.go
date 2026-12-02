package main

import (
	"container/heap"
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

type location struct {
	row       int
	column    int
	direction int
}

type locationWithCost struct {
	location location
	heatLost int
}

type priorityQueue []locationWithCost

func (pq priorityQueue) Len() int {
	return len(pq)
}

func (pq priorityQueue) Less(i int, j int) bool {
	return pq[i].heatLost < pq[j].heatLost
}

func (pq priorityQueue) Swap(i int, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *priorityQueue) Push(value any) {
	*pq = append(*pq, value.(locationWithCost))
}

func (pq *priorityQueue) Pop() any {
	old := *pq
	last := old[len(old)-1]
	*pq = old[:len(old)-1]
	return last
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day17.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	return findMinHeatLoss(parseHeatMap(input), 1, 3)
}

func part2(input []string) int {
	return findMinHeatLoss(parseHeatMap(input), 4, 10)
}

func parseHeatMap(input []string) [][]int {
	heatMap := make([][]int, 0, len(input))
	for _, line := range input {
		if line == "" {
			continue
		}
		row := make([]int, len(line))
		for column := 0; column < len(line); column++ {
			row[column] = int(line[column] - '0')
		}
		heatMap = append(heatMap, row)
	}
	return heatMap
}

func findMinHeatLoss(heatMap [][]int, minSteps int, maxSteps int) int {
	endRow := len(heatMap) - 1
	endColumn := len(heatMap[0]) - 1

	visited := make(map[location]int)
	toVisit := &priorityQueue{}
	heap.Init(toVisit)

	for steps := minSteps; steps <= maxSteps; steps++ {
		heatLostRight := 0
		for column := 1; column <= steps; column++ {
			heatLostRight += heatMap[0][column]
		}
		heap.Push(toVisit, locationWithCost{location: location{row: 0, column: steps, direction: right}, heatLost: heatLostRight})

		heatLostDown := 0
		for row := 1; row <= steps; row++ {
			heatLostDown += heatMap[row][0]
		}
		heap.Push(toVisit, locationWithCost{location: location{row: steps, column: 0, direction: down}, heatLost: heatLostDown})
	}

	for toVisit.Len() > 0 {
		current := heap.Pop(toVisit).(locationWithCost)

		if current.location.row == endRow && current.location.column == endColumn {
			return current.heatLost
		}

		if previous, ok := visited[current.location]; ok && current.heatLost >= previous {
			continue
		}
		visited[current.location] = current.heatLost

		switch current.location.direction {
		case up, down:
			pushMovements(heatMap, toVisit, visited, current, 0, -1, left, minSteps, maxSteps)
			pushMovements(heatMap, toVisit, visited, current, 0, 1, right, minSteps, maxSteps)
		case left, right:
			pushMovements(heatMap, toVisit, visited, current, -1, 0, up, minSteps, maxSteps)
			pushMovements(heatMap, toVisit, visited, current, 1, 0, down, minSteps, maxSteps)
		}
	}

	return -1
}

func pushMovements(
	heatMap [][]int,
	toVisit *priorityQueue,
	visited map[location]int,
	current locationWithCost,
	deltaRow int,
	deltaColumn int,
	direction int,
	minSteps int,
	maxSteps int,
) {
	for steps := minSteps; steps <= maxSteps; steps++ {
		nextRow := current.location.row + deltaRow*steps
		nextColumn := current.location.column + deltaColumn*steps
		if nextRow < 0 || nextRow >= len(heatMap) || nextColumn < 0 || nextColumn >= len(heatMap[0]) {
			return
		}

		heatLost := current.heatLost
		for step := 1; step <= steps; step++ {
			heatLost += heatMap[current.location.row+deltaRow*step][current.location.column+deltaColumn*step]
		}

		nextLocation := location{row: nextRow, column: nextColumn, direction: direction}
		if _, ok := visited[nextLocation]; !ok {
			heap.Push(toVisit, locationWithCost{location: nextLocation, heatLost: heatLost})
		}
	}
}
