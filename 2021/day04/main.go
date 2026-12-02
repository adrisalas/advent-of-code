package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type box struct {
	number  int
	checked bool
}

func (b *box) check() {
	b.checked = true
}

type board struct {
	rows [][]*box
}

func (b *board) checkNumber(number int) {
	for _, row := range b.rows {
		for _, box := range row {
			if box.number == number {
				box.check()
			}
		}
	}
}

func (b *board) checkWin() bool {
	won := false

	for _, row := range b.rows {
		allChecked := true
		for _, box := range row {
			if !box.checked {
				allChecked = false
				break
			}
		}
		if allChecked {
			won = true
		}
	}

	if !won {
		for i := range b.rows {
			column := true
			for _, row := range b.rows {
				column = column && row[i].checked
			}
			won = column
			if won {
				break
			}
		}
	}

	return won
}

func main() {
	input := utils.ReadFileToStringSlice(2021, "day04.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	numbers := readNumbers(input)
	boards := readBoards(input)

	for _, number := range numbers {
		for i := range boards {
			boards[i].checkNumber(number)
		}

		if board := firstWinningBoard(boards); board != nil {
			return sumUnmarkedNumbers(board) * number
		}
	}

	panic("No board won")
}

func readNumbers(input []string) []int {
	fields := strings.Split(input[0], ",")
	numbers := make([]int, 0, len(fields))
	for _, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}
	return numbers
}

func readBoards(input []string) []board {
	boards := make([]board, 0)
	var boardBuffer [][]*box

	for i := 2; i < len(input); i++ {
		if input[i] != "" {
			var line []*box
			for _, field := range strings.Fields(input[i]) {
				number, err := strconv.Atoi(field)
				if err != nil {
					panic(err)
				}
				line = append(line, &box{number: number})
			}
			boardBuffer = append(boardBuffer, line)
		} else if len(boardBuffer) > 0 {
			boards = append(boards, board{rows: boardBuffer})
			boardBuffer = nil
		}
	}

	if len(boardBuffer) > 0 {
		boards = append(boards, board{rows: boardBuffer})
	}

	return boards
}

func sumUnmarkedNumbers(board *board) int {
	total := 0
	for _, row := range board.rows {
		for _, box := range row {
			if !box.checked {
				total += box.number
			}
		}
	}
	return total
}

func part2(input []string) int {
	numbers := readNumbers(input)
	boards := readBoards(input)

	lastBoardToWinScore := -1
	lastNumberToWin := -1

	for _, number := range numbers {
		for i := range boards {
			boards[i].checkNumber(number)
		}

		if board := firstWinningBoard(boards); board != nil {
			lastBoardToWinScore = sumUnmarkedNumbers(board)
			lastNumberToWin = number
		}

		remaining := boards[:0]
		for i := range boards {
			if !boards[i].checkWin() {
				remaining = append(remaining, boards[i])
			}
		}
		boards = remaining
	}

	if lastBoardToWinScore == -1 || lastNumberToWin == -1 {
		panic("No board won")
	}

	return lastBoardToWinScore * lastNumberToWin
}

func firstWinningBoard(boards []board) *board {
	for i := range boards {
		if boards[i].checkWin() {
			return &boards[i]
		}
	}
	return nil
}
