package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	barcodes := utils.ReadFileToStringSlice(2026, "day04.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(barcodes))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(barcodes))
	utils.PrintTimeTook(start)
}

func part1(barcodes []string) int {
	sum := 0

	for _, barcode := range barcodes {
		sum += minimumCode(barcode)
	}
	return sum
}

func minimumCode(barcode string) int {
	for codeLength := 1; ; codeLength++ {
		if fitsPeriod(barcode, codeLength) {
			return codeLength
		}
	}
}

func fitsPeriod(barcode string, codeLength int) bool {
	code := make([]byte, codeLength)
	for i := 0; i < len(barcode); i++ {
		r := barcode[i]
		if r == '?' {
			continue
		}
		positionInCode := i % codeLength
		if code[positionInCode] == 0 {
			code[positionInCode] = r
		} else if code[positionInCode] != r {
			return false
		}
	}
	return true
}

func part2(barcodes []string) int {
	return minimumCode(strings.Join(barcodes, ""))
}
