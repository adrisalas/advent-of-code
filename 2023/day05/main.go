package main

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var doubleNewLineRegex = regexp.MustCompile(`\r?\n\r?\n`)
var newLineRegex = regexp.MustCompile(`\r?\n`)

type seedRange struct {
	start int64
	end   int64
}

type rangeDecoder struct {
	from     int64
	quantity int64
	to       int64
}

type decoder []rangeDecoder
type decoders []decoder

func main() {
	input := strings.TrimRight(utils.ReadFileToString(2023, "day05.txt"), "\n")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input string) int64 {
	inputChunks := doubleNewLineRegex.Split(input, -1)

	seeds := parseSeeds(inputChunks[0])
	decoders := buildDecoders(inputChunks)

	result := int64(0)
	for index, seed := range seeds {
		decoded := decoders.decode(seed)
		if index == 0 || decoded < result {
			result = decoded
		}
	}
	return result
}

func part2(input string) int64 {
	inputChunks := doubleNewLineRegex.Split(input, -1)

	values := parseSeeds(inputChunks[0])
	rangedSeeds := make([]seedRange, 0, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		rangedSeeds = append(rangedSeeds, seedRange{start: values[i], end: values[i] + values[i+1]})
	}

	decoders := buildDecoders(inputChunks)
	result := decoders.decodeRanges(rangedSeeds)
	if len(result) == 0 {
		return -1
	}

	minimum := result[0].start
	for _, r := range result[1:] {
		if r.start < minimum {
			minimum = r.start
		}
	}
	return minimum
}

func parseSeeds(chunk string) []int64 {
	fields := strings.Fields(strings.Split(chunk, ":")[1])
	values := make([]int64, 0, len(fields))
	for _, field := range fields {
		value, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			panic(err)
		}
		values = append(values, value)
	}
	return values
}

func buildDecoders(inputChunks []string) decoders {
	decoders := make(decoders, 0, len(inputChunks)-1)
	for _, chunk := range inputChunks[1:] {
		decoders = append(decoders, buildDecoder(newLineRegex.Split(chunk, -1)))
	}
	return decoders
}

func buildDecoder(lines []string) decoder {
	result := make(decoder, 0, len(lines)-1)
	for _, line := range lines[1:] {
		fields := strings.Split(line, " ")
		if len(fields) != 3 {
			continue
		}

		to, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			panic(err)
		}
		from, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			panic(err)
		}
		quantity, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			panic(err)
		}

		result = append(result, rangeDecoder{from: from, quantity: quantity, to: to})
	}
	return result
}

func (d decoder) decode(value int64) int64 {
	for _, rangeDecoder := range d {
		end := rangeDecoder.from + rangeDecoder.quantity
		if value >= rangeDecoder.from && value <= end {
			return rangeDecoder.to + value - rangeDecoder.from
		}
	}
	return value
}

func (d rangeDecoder) decode(value int64) int64 {
	return d.to + value - d.from
}

func (d decoders) decode(value int64) int64 {
	current := value
	for _, decoder := range d {
		current = decoder.decode(current)
	}
	return current
}

func (d decoders) decodeRanges(ranges []seedRange) []seedRange {
	current := ranges
	for _, decoder := range d {
		current = decoder.decodeRanges(current)
	}
	return current
}

func (d decoder) decodeRanges(ranges []seedRange) []seedRange {
	var consumedSeeds []seedRange
	var newSeeds []seedRange

	for _, rangeDecoder := range d {
		for _, r := range ranges {
			intersectionMin := max(rangeDecoder.from, r.start)
			intersectionMax := min(rangeDecoder.from+rangeDecoder.quantity, r.end)
			if intersectionMin > intersectionMax {
				continue
			}

			consumedSeeds = append(consumedSeeds, seedRange{start: intersectionMin, end: intersectionMax})
			newSeeds = append(newSeeds, seedRange{
				start: rangeDecoder.decode(intersectionMin),
				end:   rangeDecoder.decode(intersectionMax),
			})
		}
	}

	normalizedConsumedSeeds := normalize(distinct(consumedSeeds))
	normalizedRangedSeeds := normalize(ranges)
	nonConsumedSeeds := removeRanges(normalizedRangedSeeds, normalizedConsumedSeeds)

	return normalize(append(nonConsumedSeeds, newSeeds...))
}

func distinct(ranges []seedRange) []seedRange {
	seen := make(map[seedRange]struct{}, len(ranges))
	result := make([]seedRange, 0, len(ranges))
	for _, r := range ranges {
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		result = append(result, r)
	}
	return result
}

func normalize(ranges []seedRange) []seedRange {
	if len(ranges) == 0 {
		return nil
	}

	sortedRanges := append([]seedRange(nil), ranges...)
	sort.Slice(sortedRanges, func(i int, j int) bool {
		return sortedRanges[i].start < sortedRanges[j].start
	})

	result := make([]seedRange, 0, len(sortedRanges))
	currentRange := sortedRanges[0]

	for _, nextRange := range sortedRanges[1:] {
		if currentRange.end >= nextRange.start-1 {
			currentRange.end = max(currentRange.end, nextRange.end)
		} else {
			result = append(result, currentRange)
			currentRange = nextRange
		}
	}

	return append(result, currentRange)
}

func removeRanges(ranges []seedRange, toRemove []seedRange) []seedRange {
	result := append([]seedRange(nil), ranges...)

	pivot1 := 0
	pivot2 := 0

	for pivot1 < len(result) && pivot2 < len(toRemove) {
		range1 := result[pivot1]
		range2 := toRemove[pivot2]

		switch {
		case range1.end < range2.start:
			pivot1++
		case range1.start > range2.end:
			pivot2++
		case range1.start < range2.start && range1.end <= range2.end:
			result[pivot1] = seedRange{start: range1.start, end: range2.start - 1}
			pivot1++
		case range1.start >= range2.start && range1.end <= range2.end:
			result = slices.Delete(result, pivot1, pivot1+1)
		case range1.start >= range2.start && range1.end > range2.end:
			result[pivot1] = seedRange{start: range2.end + 1, end: range1.end}
			pivot2++
		default:
			result[pivot1] = seedRange{start: range1.start, end: range2.start - 1}
			result = slices.Insert(result, pivot1+1, seedRange{start: range2.end + 1, end: range1.end})
			pivot2++
		}
	}

	return result
}
