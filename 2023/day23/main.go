package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type trailPoint struct {
	row    int
	column int
}

type trailEdge struct {
	point  trailPoint
	weight int
}

func main() {
	input := trimTrailingEmptyLines(utils.ReadFileToStringSlice(2023, "day23.txt"))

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

func part1(trails []string) int {
	visited := newVisited(trails)
	from := trailPoint{row: 0, column: 1}
	target := trailPoint{row: len(trails) - 1, column: len(trails[0]) - 2}

	return longestHike(from, target, 0, visited, pathGeneratorPart1(trails))
}

func part2(trails []string) int {
	visited := newVisited(trails)
	from := trailPoint{row: 0, column: 1}
	target := trailPoint{row: len(trails) - 1, column: len(trails[0]) - 2}

	return longestHike(from, target, 0, visited, pathGeneratorPart2(trails, from, target))
}

func newVisited(trails []string) [][]bool {
	visited := make([][]bool, len(trails))
	for row := range trails {
		visited[row] = make([]bool, len(trails[0]))
	}
	return visited
}

func longestHike(from trailPoint, target trailPoint, distance int, visited [][]bool, pathGenerator func(trailPoint) []trailEdge) int {
	if from == target {
		return distance
	}

	visited[from.row][from.column] = true
	maxDistance := -1
	for _, path := range pathGenerator(from) {
		if visited[path.point.row][path.point.column] {
			continue
		}
		candidate := longestHike(path.point, target, distance+path.weight, visited, pathGenerator)
		if candidate > maxDistance {
			maxDistance = candidate
		}
	}
	visited[from.row][from.column] = false

	if maxDistance == -1 {
		return 0
	}
	return maxDistance
}

func pathGeneratorPart1(trails []string) func(trailPoint) []trailEdge {
	return func(point trailPoint) []trailEdge {
		switch trails[point.row][point.column] {
		case '>':
			return []trailEdge{{trailPoint{point.row, point.column + 1}, 1}}
		case '<':
			return []trailEdge{{trailPoint{point.row, point.column - 1}, 1}}
		case 'v':
			return []trailEdge{{trailPoint{point.row + 1, point.column}, 1}}
		case '^':
			return []trailEdge{{trailPoint{point.row - 1, point.column}, 1}}
		default:
			var edges []trailEdge
			for _, next := range validPathsFrom(trails, point) {
				edges = append(edges, trailEdge{next, 1})
			}
			return edges
		}
	}
}

func validPathsFrom(trails []string, point trailPoint) []trailPoint {
	var paths []trailPoint

	if point.row-1 >= 0 && trails[point.row-1][point.column] != '#' {
		paths = append(paths, trailPoint{point.row - 1, point.column})
	}
	if point.row+1 < len(trails) && trails[point.row+1][point.column] != '#' {
		paths = append(paths, trailPoint{point.row + 1, point.column})
	}
	if point.column-1 >= 0 && trails[point.row][point.column-1] != '#' {
		paths = append(paths, trailPoint{point.row, point.column - 1})
	}
	if point.column+1 < len(trails[0]) && trails[point.row][point.column+1] != '#' {
		paths = append(paths, trailPoint{point.row, point.column + 1})
	}

	return paths
}

func pathGeneratorPart2(trails []string, from trailPoint, target trailPoint) func(trailPoint) []trailEdge {
	junctions := map[trailPoint][]trailEdge{
		from:   nil,
		target: nil,
	}

	for row := range trails {
		for column := 0; column < len(trails[row]); column++ {
			if trails[row][column] != '.' {
				continue
			}
			point := trailPoint{row, column}
			if len(validPathsFrom(trails, point)) > 2 {
				junctions[point] = nil
			}
		}
	}

	for junctionEdge := range junctions {
		edges := map[trailPoint]struct{}{junctionEdge: {}}
		visited := map[trailPoint]struct{}{junctionEdge: {}}
		distance := 0

		for len(edges) > 0 {
			distance++
			nextEdges := make(map[trailPoint]struct{})

			for point := range edges {
				for _, next := range validPathsFrom(trails, point) {
					if _, ok := visited[next]; ok {
						continue
					}

					if _, isJunction := junctions[next]; isJunction {
						junctions[junctionEdge] = append(junctions[junctionEdge], trailEdge{next, distance})
					} else {
						nextEdges[next] = struct{}{}
						visited[next] = struct{}{}
					}
				}
			}

			edges = nextEdges
		}
	}

	return func(point trailPoint) []trailEdge {
		return junctions[point]
	}
}
