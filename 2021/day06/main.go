package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2021, "day06.txt")[0]

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func solve(input string, days int) int64 {
	lanternFishes := lanternFishes(input)
	simulateDays(lanternFishes, days)
	return countLanternFishes(lanternFishes)
}

func part1(input string) int64 {
	return solve(input, 80)
}

func part2(input string) int64 {
	return solve(input, 256)
}

func lanternFishes(input string) map[int]int64 {
	lanternFishes := make(map[int]int64)

	for _, value := range strings.Split(input, ",") {
		days, err := strconv.Atoi(value)
		if err != nil {
			panic(err)
		}
		lanternFishes[days]++
	}

	return lanternFishes
}

func countLanternFishes(lanternFishes map[int]int64) int64 {
	var total int64
	for _, count := range lanternFishes {
		total += count
	}
	return total
}

func simulateDays(lanternFishes map[int]int64, days int) {
	for i := 0; i < days; i++ {
		reproduced := lanternFishes[0]
		for day := 0; day < 8; day++ {
			lanternFishes[day] = lanternFishes[day+1]
		}
		lanternFishes[6] += reproduced
		lanternFishes[8] = reproduced
	}
}
