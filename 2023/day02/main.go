package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var gameIDPattern = regexp.MustCompile(`(Game) (\d+)`)
var greenPattern = regexp.MustCompile(`(\d+) (green)`)
var bluePattern = regexp.MustCompile(`(\d+) (blue)`)
var redPattern = regexp.MustCompile(`(\d+) (red)`)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day02.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	total := 0
	for _, game := range input {
		if game == "" {
			continue
		}

		valid := true
		for _, set := range strings.Split(game, ";") {
			if !isValid(set, 14, 13, 12) {
				valid = false
				break
			}
		}
		if valid {
			total += extractGameID(game)
		}
	}
	return total
}

func part2(input []string) int {
	total := 0
	for _, game := range input {
		if game == "" {
			continue
		}
		total += calculatePower(game)
	}
	return total
}

func isValid(set string, maxBlue int, maxGreen int, maxRed int) bool {
	blue := extractColor(set, bluePattern)
	red := extractColor(set, redPattern)
	green := extractColor(set, greenPattern)

	return blue <= maxBlue && green <= maxGreen && red <= maxRed
}

func extractColor(set string, pattern *regexp.Regexp) int {
	matches := pattern.FindStringSubmatch(set)
	if matches == nil {
		return 0
	}
	value, err := strconv.Atoi(matches[1])
	if err != nil {
		panic(err)
	}
	return value
}

func extractGameID(set string) int {
	matches := gameIDPattern.FindStringSubmatch(set)
	if matches == nil {
		return 0
	}
	value, err := strconv.Atoi(matches[2])
	if err != nil {
		panic(err)
	}
	return value
}

func calculatePower(game string) int {
	maxBlue := 0
	maxRed := 0
	maxGreen := 0

	for _, set := range strings.Split(game, ";") {
		if blue := extractColor(set, bluePattern); blue > maxBlue {
			maxBlue = blue
		}
		if red := extractColor(set, redPattern); red > maxRed {
			maxRed = red
		}
		if green := extractColor(set, greenPattern); green > maxGreen {
			maxGreen = green
		}
	}

	return maxGreen * maxRed * maxBlue
}
