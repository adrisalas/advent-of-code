package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const (
	directionForward = "forward"
	directionDown    = "down"
	directionUp      = "up"
)

type command struct {
	direction string
	unit      int
}

func main() {
	input := utils.ReadFileToStringSlice(2021, "day02.txt")
	commands := readCommands(input)

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(commands))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(commands))
	utils.PrintTimeTook(start)
}

func part1(commands []command) int {
	depth := 0
	horizontal := 0

	for _, command := range commands {
		switch command.direction {
		case directionForward:
			horizontal += command.unit
		case directionDown:
			depth += command.unit
		case directionUp:
			if depth-command.unit > 0 {
				depth -= command.unit
			} else {
				depth = 0
			}
		}
	}

	return depth * horizontal
}

func part2(commands []command) int {
	depth := 0
	horizontal := 0
	aim := 0

	for _, command := range commands {
		switch command.direction {
		case directionForward:
			horizontal += command.unit
			depth += command.unit * aim
		case directionDown:
			aim += command.unit
		case directionUp:
			aim -= command.unit
		}
	}

	return depth * horizontal
}

func readCommands(input []string) []command {
	commands := make([]command, 0, len(input))
	for _, line := range input {
		if line == "" {
			continue
		}
		words := strings.Fields(line)
		unit, err := strconv.Atoi(words[1])
		if err != nil {
			panic(err)
		}
		commands = append(commands, command{direction: words[0], unit: unit})
	}
	return commands
}
