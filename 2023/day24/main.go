package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type vector struct {
	x int64
	y int64
	z int64
}

type hailstone struct {
	location vector
	velocity vector
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day24.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	return countIntersections(getHailstones(input), 200_000_000_000_000, 400_000_000_000_000)
}

func part2(input []string) int64 {
	hailstones := getHailstones(input)
	rows := buildEquations(hailstones)
	solution := solveLinearSystem(rows)

	sum := new(big.Rat)
	for i := 0; i < 3; i++ {
		sum.Add(sum, &solution[i])
	}

	if !sum.IsInt() {
		panic("Rock position is not an integer")
	}
	return sum.Num().Int64()
}

func getHailstones(input []string) []hailstone {
	var hailstones []hailstone
	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "@")
		location := strings.Split(parts[0], ",")
		velocity := strings.Split(parts[1], ",")

		hailstones = append(hailstones, hailstone{
			location: vector{
				x: toInt64(location[0]),
				y: toInt64(location[1]),
				z: toInt64(location[2]),
			},
			velocity: vector{
				x: toInt64(velocity[0]),
				y: toInt64(velocity[1]),
				z: toInt64(velocity[2]),
			},
		})
	}
	return hailstones
}

func toInt64(value string) int64 {
	number, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		panic(err)
	}
	return number
}

func countIntersections(hailstones []hailstone, atLeast int64, atMost int64) int {
	count := 0
	for i := 0; i < len(hailstones); i++ {
		for j := i + 1; j < len(hailstones); j++ {
			first := hailstones[i]
			second := hailstones[j]

			firstSlope := float64(first.velocity.y) / float64(first.velocity.x)
			secondSlope := float64(second.velocity.y) / float64(second.velocity.x)
			if firstSlope == secondSlope {
				continue
			}

			firstA := -firstSlope
			firstC := -firstSlope*float64(first.location.x) + float64(first.location.y)
			secondA := -secondSlope
			secondC := -secondSlope*float64(second.location.x) + float64(second.location.y)

			determinant := firstA - secondA
			x := (firstC - secondC) / determinant
			y := (firstA*secondC - secondA*firstC) / determinant

			firstIsFuture := (x-float64(first.location.x))*float64(first.velocity.x) >= 0 &&
				(y-float64(first.location.y))*float64(first.velocity.y) >= 0
			secondIsFuture := (x-float64(second.location.x))*float64(second.velocity.x) >= 0 &&
				(y-float64(second.location.y))*float64(second.velocity.y) >= 0

			if firstIsFuture && secondIsFuture &&
				float64(atLeast) <= x && x <= float64(atMost) &&
				float64(atLeast) <= y && y <= float64(atMost) {
				count++
			}
		}
	}
	return count
}

func buildEquations(hailstones []hailstone) [][7]big.Rat {
	var rows [][7]big.Rat

	for i := 1; i < len(hailstones) && i <= 3; i++ {
		first := hailstones[0]
		second := hailstones[i]

		a := subtract(second.velocity, first.velocity)
		b := subtract(second.location, first.location)
		c := subtract(cross(second.location, second.velocity), cross(first.location, first.velocity))

		var row0 [7]big.Rat
		row0[1] = rat(a.z)
		row0[2] = rat(-a.y)
		row0[4] = rat(b.z)
		row0[5] = rat(-b.y)
		row0[6] = rat(c.x)
		rows = append(rows, row0)

		var row1 [7]big.Rat
		row1[0] = rat(-a.z)
		row1[2] = rat(a.x)
		row1[3] = rat(-b.z)
		row1[5] = rat(b.x)
		row1[6] = rat(c.y)
		rows = append(rows, row1)

		var row2 [7]big.Rat
		row2[0] = rat(a.y)
		row2[1] = rat(-a.x)
		row2[3] = rat(b.y)
		row2[4] = rat(-b.x)
		row2[6] = rat(c.z)
		rows = append(rows, row2)
	}

	return rows
}

func subtract(a vector, b vector) vector {
	return vector{x: a.x - b.x, y: a.y - b.y, z: a.z - b.z}
}

func cross(a vector, b vector) vector {
	return vector{
		x: a.y*b.z - a.z*b.y,
		y: a.z*b.x - a.x*b.z,
		z: a.x*b.y - a.y*b.x,
	}
}

func rat(value int64) big.Rat {
	var result big.Rat
	result.SetInt64(value)
	return result
}

func solveLinearSystem(rows [][7]big.Rat) []big.Rat {
	const variables = 6
	rowCount := len(rows)

	where := make([]int, variables)
	for i := range where {
		where[i] = -1
	}

	pivotRow := 0
	for column := 0; column < variables && pivotRow < rowCount; column++ {
		selected := -1
		for row := pivotRow; row < rowCount; row++ {
			if rows[row][column].Sign() != 0 {
				selected = row
				break
			}
		}
		if selected == -1 {
			continue
		}

		rows[pivotRow], rows[selected] = rows[selected], rows[pivotRow]

		pivot := new(big.Rat).Set(&rows[pivotRow][column])
		for currentColumn := column; currentColumn <= variables; currentColumn++ {
			value := new(big.Rat).Quo(&rows[pivotRow][currentColumn], pivot)
			rows[pivotRow][currentColumn].Set(value)
		}

		for row := 0; row < rowCount; row++ {
			if row == pivotRow {
				continue
			}
			factor := new(big.Rat).Set(&rows[row][column])
			if factor.Sign() == 0 {
				continue
			}
			for currentColumn := column; currentColumn <= variables; currentColumn++ {
				product := new(big.Rat).Mul(factor, &rows[pivotRow][currentColumn])
				value := new(big.Rat).Sub(&rows[row][currentColumn], product)
				rows[row][currentColumn].Set(value)
			}
		}

		where[column] = pivotRow
		pivotRow++
	}

	for row := pivotRow; row < rowCount; row++ {
		allZero := true
		for column := 0; column < variables; column++ {
			if rows[row][column].Sign() != 0 {
				allZero = false
				break
			}
		}
		if allZero && rows[row][variables].Sign() != 0 {
			panic("No solution")
		}
	}

	solution := make([]big.Rat, variables)
	for column := 0; column < variables; column++ {
		if where[column] == -1 {
			panic("No unique solution")
		}
		solution[column].Set(&rows[where[column]][variables])
	}
	return solution
}
