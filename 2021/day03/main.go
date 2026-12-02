package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const (
	one  = '1'
	zero = '0'
)

func main() {
	input := trimTrailingEmptyLines(utils.ReadFileToStringSlice(2021, "day03.txt"))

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

func part1(input []string) int {
	mostCommonBit := findMostCommonBit(input)
	gammaRate, _ := strconv.ParseInt(mostCommonBit, 2, 64)
	leastCommonBit := reverse(mostCommonBit)
	epsilonRate, _ := strconv.ParseInt(leastCommonBit, 2, 64)

	return int(gammaRate * epsilonRate)
}

func findMostCommonBit(input []string) string {
	if len(input) == 0 {
		panic("Input shouldn't be empty")
	}

	mostCommonBits := make([]int, len(input[0]))

	for _, number := range input {
		for index, bit := range number {
			if bit == one {
				mostCommonBits[index]++
			} else {
				mostCommonBits[index]--
			}
		}
	}

	var result strings.Builder
	for _, counter := range mostCommonBits {
		if counter > 0 {
			result.WriteByte(one)
		} else {
			result.WriteByte(zero)
		}
	}

	return result.String()
}

func reverse(input string) string {
	var result strings.Builder
	for _, bit := range input {
		if bit == one {
			result.WriteByte(zero)
		} else {
			result.WriteByte(one)
		}
	}
	return result.String()
}

func part2(input []string) int {
	oxygenGeneratorRating := oxygenGeneratorRating(input)
	co2ScrubberRating := co2ScrubberRating(input)

	return oxygenGeneratorRating * co2ScrubberRating
}

func oxygenGeneratorRating(input []string) int {
	return ratingCalculator(input, getMostCommonBitForPosition)
}

func co2ScrubberRating(input []string) int {
	return ratingCalculator(input, getLeastCommonBitForPosition)
}

func ratingCalculator(input []string, extractBit func([]string, int) byte) int {
	rating := -1
	position := 0
	data := input

	for rating == -1 && position < len(input) {
		bit := extractBit(data, position)
		data = extractDataByBitInPosition(data, bit, position)
		position++
		if len(data) == 1 {
			value, _ := strconv.ParseInt(data[0], 2, 64)
			rating = int(value)
		}
	}

	return rating
}

func getMostCommonBitForPosition(input []string, position int) byte {
	counter := 0
	for _, number := range input {
		if number[position] == one {
			counter++
		} else {
			counter--
		}
	}
	if counter >= 0 {
		return one
	}
	return zero
}

func getLeastCommonBitForPosition(input []string, position int) byte {
	mostCommonBit := getMostCommonBitForPosition(input, position)
	if mostCommonBit == zero {
		return one
	}
	return zero
}

func extractDataByBitInPosition(data []string, mostCommonBit byte, position int) []string {
	filtered := make([]string, 0, len(data))
	for _, number := range data {
		if number[position] == mostCommonBit {
			filtered = append(filtered, number)
		}
	}
	return filtered
}
