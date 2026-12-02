package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type coordinateRange struct {
	start int
	end   int
}

type brick struct {
	rowRange    coordinateRange
	columnRange coordinateRange
	heightRange coordinateRange
	id          int
}

type surfacePoint struct {
	row    int
	column int
}

type surfaceSupport struct {
	id     int
	height int
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day22.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	bricks := getBricks(input)
	brickSupportedBy := getSupportedBy(bricks)

	soleSupporters := make(map[int]struct{})
	for _, supporters := range brickSupportedBy {
		if len(supporters) == 1 {
			for supporter := range supporters {
				soleSupporters[supporter] = struct{}{}
			}
		}
	}

	return len(bricks) - len(soleSupporters)
}

func part2(input []string) int {
	bricks := getBricks(input)

	bricksSupportedBy := getSupportedBy(bricks)
	bricksSupporting := reverse(bricksSupportedBy)

	total := 0
	for _, current := range bricks {
		bricksThatWouldFall := map[int]struct{}{current.id: {}}
		nextBricksFalling := bricksSupporting[current.id]

		for len(nextBricksFalling) > 0 {
			builder := make(map[int]struct{})
			for next := range nextBricksFalling {
				if len(supportedByExcept(bricksSupportedBy[next], bricksThatWouldFall)) == 0 {
					bricksThatWouldFall[next] = struct{}{}
					for supported := range bricksSupporting[next] {
						builder[supported] = struct{}{}
					}
				}
			}
			nextBricksFalling = builder
		}

		total += len(bricksThatWouldFall) - 1
	}
	return total
}

func supportedByExcept(supporters map[int]struct{}, removed map[int]struct{}) map[int]struct{} {
	result := make(map[int]struct{})
	for supporter := range supporters {
		if _, ok := removed[supporter]; !ok {
			result[supporter] = struct{}{}
		}
	}
	return result
}

func getBricks(input []string) []brick {
	bricks := make([]brick, 0, len(input))
	for id, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "~")
		first := strings.Split(parts[0], ",")
		second := strings.Split(parts[1], ",")

		bricks = append(bricks, brick{
			rowRange:    coordinateRange{start: toInt(first[0]), end: toInt(second[0])},
			columnRange: coordinateRange{start: toInt(first[1]), end: toInt(second[1])},
			heightRange: coordinateRange{start: toInt(first[2]), end: toInt(second[2])},
			id:          id,
		})
	}

	sort.SliceStable(bricks, func(i int, j int) bool {
		return bricks[i].heightRange.start < bricks[j].heightRange.start
	})
	return bricks
}

func toInt(value string) int {
	number, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	return number
}

func (b *brick) eagleView() []surfacePoint {
	var points []surfacePoint
	for row := b.rowRange.start; row <= b.rowRange.end; row++ {
		for column := b.columnRange.start; column <= b.columnRange.end; column++ {
			points = append(points, surfacePoint{row: row, column: column})
		}
	}
	return points
}

func (b *brick) startHeightAt(height int) {
	length := b.heightRange.end - b.heightRange.start + 1
	b.heightRange = coordinateRange{start: height, end: height + length - 1}
}

func getSupportedBy(bricks []brick) map[int]map[int]struct{} {
	supportedBy := make(map[int]map[int]struct{})
	surfaceToHeight := make(map[surfacePoint]surfaceSupport)

	for i := range bricks {
		current := &bricks[i]
		surface := current.eagleView()

		maxHeight := 0
		for _, point := range surface {
			if support, ok := surfaceToHeight[point]; ok && support.height > maxHeight {
				maxHeight = support.height
			}
		}

		current.startHeightAt(maxHeight + 1)

		for _, point := range surface {
			support, ok := surfaceToHeight[point]
			if ok && support.height == maxHeight {
				if supportedBy[current.id] == nil {
					supportedBy[current.id] = make(map[int]struct{})
				}
				supportedBy[current.id][support.id] = struct{}{}
			}
			surfaceToHeight[point] = surfaceSupport{id: current.id, height: current.heightRange.end}
		}
	}

	return supportedBy
}

func reverse(supportedBy map[int]map[int]struct{}) map[int]map[int]struct{} {
	reversed := make(map[int]map[int]struct{})
	for key, value := range supportedBy {
		for supporter := range value {
			if reversed[supporter] == nil {
				reversed[supporter] = make(map[int]struct{})
			}
			reversed[supporter][key] = struct{}{}
		}
	}
	return reversed
}
