package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

func main() {
	input := utils.ReadFileToStringSlice(2023, "day08.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	instructions, network := parseNetwork(input)

	iterator := 0
	key := "AAA"
	for key != "ZZZ" {
		leftOrRight := instructions[iterator%len(instructions)]
		if leftOrRight == 0 {
			key = network[key][0]
		} else {
			key = network[key][1]
		}
		iterator++
	}
	return iterator
}

func part2(input []string) int64 {
	instructions, network := parseNetwork(input)

	var result int64 = 1
	for key := range network {
		if !strings.HasSuffix(key, "A") {
			continue
		}

		var iterator int64
		current := key
		for !strings.HasSuffix(current, "Z") {
			leftOrRight := instructions[int(iterator%int64(len(instructions)))]
			if leftOrRight == 0 {
				current = network[current][0]
			} else {
				current = network[current][1]
			}
			iterator++
		}
		result = lcm(result, iterator)
	}
	return result
}

func parseNetwork(input []string) ([]int, map[string][2]string) {
	instructions := make([]int, 0, len(input[0]))
	for _, instruction := range input[0] {
		if instruction == 'L' {
			instructions = append(instructions, 0)
		} else {
			instructions = append(instructions, 1)
		}
	}

	network := make(map[string][2]string)
	for _, line := range input[2:] {
		if line == "" {
			continue
		}

		parts := strings.Split(line, " = (")
		key := parts[0]
		rest := parts[1]
		network[key] = [2]string{rest[0:3], rest[5:8]}
	}

	return instructions, network
}

func lcm(a int64, b int64) int64 {
	return (a * b) / gcd(a, b)
}

func gcd(a int64, b int64) int64 {
	if a != 0 {
		return gcd(b%a, a)
	}
	return b
}
