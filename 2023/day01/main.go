package main

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var digitRegex = regexp.MustCompile("[0-9]")
var digitOrWordRegex = regexp.MustCompile("[0-9]|one|two|three|four|five|six|seven|eight|nine")

func main() {
	input := utils.ReadFileToStringSlice(2023, "day01.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	total := 0
	for _, line := range input {
		if line == "" {
			continue
		}

		results := digitRegex.FindAllString(line, -1)
		firstDigit := results[0]
		lastDigit := results[len(results)-1]

		number, err := strconv.Atoi(firstDigit + lastDigit)
		if err != nil {
			panic(err)
		}
		total += number
	}
	return total
}

func part2(input []string) int {
	total := 0
	for _, line := range input {
		if line == "" {
			continue
		}

		firstDigit := toSingleDigit(firstMatch(line))
		lastDigit := toSingleDigit(lastMatch(line))

		number, err := strconv.Atoi(strconv.Itoa(firstDigit) + strconv.Itoa(lastDigit))
		if err != nil {
			panic(err)
		}
		total += number
	}
	return total
}

func firstMatch(line string) string {
	return digitOrWordRegex.FindString(line)
}

func lastMatch(line string) string {
	last := ""
	for position := len(line); last == "" && position >= 0; position-- {
		last = digitOrWordRegex.FindString(line[position:])
	}
	return last
}

func toSingleDigit(value string) int {
	switch value {
	case "0", "zero":
		return 0
	case "1", "one":
		return 1
	case "2", "two":
		return 2
	case "3", "three":
		return 3
	case "4", "four":
		return 4
	case "5", "five":
		return 5
	case "6", "six":
		return 6
	case "7", "seven":
		return 7
	case "8", "eight":
		return 8
	case "9", "nine":
		return 9
	default:
		panic("Invalid input")
	}
}
