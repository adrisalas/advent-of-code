package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/adrisalas/advent-of-code/golang/utils"
)

var field = []rune("roygbv")

func main() {
	program := utils.ReadFileToString(2026, "day02.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(program))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(program))
	utils.PrintTimeTook(start)
}

func part1(program string) int {
	steps := 0
	pos := 0

	for _, instruction := range program {
		for ok := true; ok; ok = instruction != field[pos] {
			steps++
			pos = (pos + 1) % len(field)
		}
	}
	return steps
}

func part2(program string) int {
	program = rearrangeProgram(program)

	return part1(program)
}

func rearrangeProgram(program string) string {
	runes := []rune(program)
	order := []rune{field[0], field[5], field[4], field[3], field[2], field[1]}
	slices.SortFunc(runes, func(a rune, b rune) int {
		indexA := slices.Index(order, a)
		indexB := slices.Index(order, b)
		return indexA - indexB
	})
	return string(runes)
}
