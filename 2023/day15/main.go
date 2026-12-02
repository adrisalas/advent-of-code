package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type lens struct {
	label  string
	length int
}

type lensBox []lens

func main() {
	input := strings.TrimRight(utils.ReadFileToString(2023, "day15.txt"), "\r\n")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input string) int {
	total := 0
	for _, step := range strings.Split(input, ",") {
		total += customHash(step)
	}
	return total
}

func part2(input string) int {
	boxes := make([]lensBox, 256)

	for _, step := range strings.Split(input, ",") {
		if strings.Contains(step, "-") {
			parts := strings.Split(step, "-")
			label := parts[0]
			boxes[customHash(label)].remove(label)
		} else {
			parts := strings.Split(step, "=")
			label := parts[0]
			length, err := strconv.Atoi(parts[1])
			if err != nil {
				panic(err)
			}
			boxes[customHash(label)].set(label, length)
		}
	}

	total := 0
	for boxNumber, box := range boxes {
		for slotNumber, lens := range box {
			total += (boxNumber + 1) * (slotNumber + 1) * lens.length
		}
	}
	return total
}

func customHash(value string) int {
	hash := 0
	for i := 0; i < len(value); i++ {
		hash = ((hash + int(value[i])) * 17) % 256
	}
	return hash
}

func (b *lensBox) remove(label string) {
	for i, current := range *b {
		if current.label == label {
			*b = append((*b)[:i], (*b)[i+1:]...)
			return
		}
	}
}

func (b *lensBox) set(label string, length int) {
	for i, current := range *b {
		if current.label == label {
			(*b)[i].length = length
			return
		}
	}
	*b = append(*b, lens{label: label, length: length})
}
