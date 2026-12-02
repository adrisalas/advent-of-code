package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var doubleNewLine = regexp.MustCompile(`\r?\n\r?\n`)
var newLine = regexp.MustCompile(`\r?\n`)

func main() {
	input := strings.TrimRight(utils.ReadFileToString(2023, "day13.txt"), "\r\n")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input string) int {
	patterns := doubleNewLine.Split(input, -1)

	total := 0
	for _, pattern := range patterns {
		lines := newLine.Split(pattern, -1)
		horizontal := horizontalReflection(lines, 0)
		vertical := verticalReflection(lines, 0)

		if horizontal != -1 {
			total += (horizontal + 1) * 100
		} else {
			total += vertical + 1
		}
	}
	return total
}

func part2(input string) int {
	patterns := doubleNewLine.Split(input, -1)

	total := 0
	for _, pattern := range patterns {
		lines := newLine.Split(pattern, -1)
		horizontal := horizontalReflection(lines, 1)
		vertical := verticalReflection(lines, 1)

		if horizontal != -1 {
			total += (horizontal + 1) * 100
		} else {
			total += vertical + 1
		}
	}
	return total
}

func horizontalReflection(pattern []string, smudgesDesired int) int {
	for row := 0; row < len(pattern)-1; row++ {
		if hasHorizontalReflectionIn(pattern, row, smudgesDesired) {
			return row
		}
	}
	return -1
}

func hasHorizontalReflectionIn(pattern []string, row int, smudgesDesired int) bool {
	left := row
	right := row + 1
	smudges := 0

	for left >= 0 && right < len(pattern) {
		smudges += countDifferentChars(pattern[left], pattern[right])
		left--
		right++
	}

	return smudges == smudgesDesired
}

func countDifferentChars(a string, b string) int {
	count := 0
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			count++
		}
	}
	return count
}

func verticalReflection(pattern []string, smudgesDesired int) int {
	for column := 0; column < len(pattern[0])-1; column++ {
		if hasVerticalReflectionIn(pattern, column, smudgesDesired) {
			return column
		}
	}
	return -1
}

func hasVerticalReflectionIn(pattern []string, column int, smudgesDesired int) bool {
	top := column
	down := column + 1
	smudges := 0

	for top >= 0 && down < len(pattern[0]) {
		topColumn := make([]byte, 0, len(pattern))
		downColumn := make([]byte, 0, len(pattern))
		for row := range pattern {
			topColumn = append(topColumn, pattern[row][top])
			downColumn = append(downColumn, pattern[row][down])
		}

		smudges += countDifferentChars(string(topColumn), string(downColumn))
		top--
		down++
	}

	return smudges == smudgesDesired
}
