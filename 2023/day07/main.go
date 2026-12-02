package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

const (
	highCard = iota + 1
	onePair
	twoPair
	threeOfAKind
	fullHouse
	fourOfAKind
	fiveOfAKind
)

type hand struct {
	cards []byte
	kind  int
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day07.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int64 {
	return solve(input, cardValuesPart1, typeGeneratorPart1)
}

func part2(input []string) int64 {
	return solve(input, cardValuesPart2, typeGeneratorPart2)
}

func solve(input []string, cardValues func(byte) int, typeGenerator func([]byte) int) int64 {
	type entry struct {
		hand hand
		bid  int64
	}

	entries := make([]entry, 0, len(input))
	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, " ")
		bid, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			panic(err)
		}

		cards := []byte(parts[0])
		entries = append(entries, entry{
			hand: hand{cards: cards, kind: typeGenerator(cards)},
			bid:  bid,
		})
	}

	sort.SliceStable(entries, func(i int, j int) bool {
		return compareHands(entries[i].hand, entries[j].hand, cardValues) < 0
	})

	var total int64
	for index, item := range entries {
		total += int64(index+1) * item.bid
	}
	return total
}

func compareHands(a hand, b hand, cardValues func(byte) int) int {
	if a.kind != b.kind {
		return a.kind - b.kind
	}

	for i := range a.cards {
		if diff := cardValues(a.cards[i]) - cardValues(b.cards[i]); diff != 0 {
			return diff
		}
	}
	return 0
}

func cardValuesPart1(card byte) int {
	switch card {
	case 'A':
		return 14
	case 'K':
		return 13
	case 'Q':
		return 12
	case 'J':
		return 11
	case 'T':
		return 10
	default:
		return int(card - '0')
	}
}

func cardValuesPart2(card byte) int {
	switch card {
	case 'A':
		return 14
	case 'K':
		return 13
	case 'Q':
		return 12
	case 'T':
		return 10
	case 'J':
		return 1
	default:
		return int(card - '0')
	}
}

func typeGeneratorPart1(cards []byte) int {
	return kindFromCounts(countCards(cards))
}

func typeGeneratorPart2(cards []byte) int {
	counts := countCards(cards)
	howManyJokers := counts['J']

	delete(counts, 'J')
	bestCard := byte('J')
	bestCount := -1
	for card, count := range counts {
		if count > bestCount {
			bestCard = card
			bestCount = count
		}
	}
	counts[bestCard] += howManyJokers

	return kindFromCounts(counts)
}

func countCards(cards []byte) map[byte]int {
	counts := make(map[byte]int)
	for _, card := range cards {
		counts[card]++
	}
	return counts
}

func kindFromCounts(counts map[byte]int) int {
	hasCount := func(target int) bool {
		for _, count := range counts {
			if count == target {
				return true
			}
		}
		return false
	}

	pairs := 0
	for _, count := range counts {
		if count == 2 {
			pairs++
		}
	}

	switch {
	case hasCount(5):
		return fiveOfAKind
	case hasCount(4):
		return fourOfAKind
	case hasCount(3) && hasCount(2):
		return fullHouse
	case hasCount(3):
		return threeOfAKind
	case pairs == 2:
		return twoPair
	case pairs == 1:
		return onePair
	default:
		return highCard
	}
}
