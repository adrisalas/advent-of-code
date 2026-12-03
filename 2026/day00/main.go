package main

import (
	"fmt"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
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
	return len(program)
}

func part2(program string) int {
	return len(program)
}
