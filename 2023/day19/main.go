package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

var doubleNewLineRegex = regexp.MustCompile(`\r?\n\r?\n`)
var newLineRegex = regexp.MustCompile(`\r?\n`)

type ratingRange struct {
	start int
	end   int
}

type workflowRule struct {
	result      string
	category    byte
	operand     byte
	value       int
	conditional bool
}

type workflow struct {
	name  string
	rules []workflowRule
}

func main() {
	input := strings.TrimRight(utils.ReadFileToString(2023, "day19.txt"), "\r\n")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input string) int {
	chunks := doubleNewLineRegex.Split(input, -1)
	workflows := parseWorkflows(chunks[0])

	total := 0
	for _, line := range newLineRegex.Split(chunks[1], -1) {
		if line == "" {
			continue
		}

		rating := parseRating(line)
		result := -1
		next := "in"

		for result == -1 {
			for _, rule := range workflows[next].rules {
				if rule.matches(rating) {
					switch rule.result {
					case "R":
						result = 0
					case "A":
						result = 0
						for _, value := range rating {
							result += value
						}
					default:
						next = rule.result
					}
					break
				}
			}
		}
		total += result
	}
	return total
}

func part2(input string) int64 {
	chunks := doubleNewLineRegex.Split(input, -1)
	workflows := parseWorkflows(chunks[0])

	return combine(workflows, "in", map[byte]ratingRange{
		'x': {1, 4000},
		'm': {1, 4000},
		'a': {1, 4000},
		's': {1, 4000},
	})
}

func parseWorkflows(chunk string) map[string]workflow {
	result := make(map[string]workflow)
	for _, line := range newLineRegex.Split(chunk, -1) {
		if line == "" {
			continue
		}

		name := strings.Split(line, "{")[0]
		rulesText := strings.Split(strings.Split(line, "{")[1], "}")[0]
		parts := strings.Split(rulesText, ",")

		rules := make([]workflowRule, 0, len(parts))
		for _, part := range parts {
			rules = append(rules, parseRule(part))
		}
		result[name] = workflow{name: name, rules: rules}
	}
	return result
}

func parseRule(value string) workflowRule {
	if strings.Contains(value, ":") {
		parts := strings.Split(value, ":")
		condition := parts[0]
		number, err := strconv.Atoi(condition[2:])
		if err != nil {
			panic(err)
		}
		return workflowRule{
			result:      parts[1],
			category:    condition[0],
			operand:     condition[1],
			value:       number,
			conditional: true,
		}
	}
	return workflowRule{result: value}
}

func parseRating(line string) map[byte]int {
	body := strings.Split(strings.Split(line, "{")[1], "}")[0]

	rating := make(map[byte]int)
	for _, part := range strings.Split(body, ",") {
		fields := strings.Split(part, "=")
		value, err := strconv.Atoi(fields[1])
		if err != nil {
			panic(err)
		}
		rating[fields[0][0]] = value
	}
	return rating
}

func (r workflowRule) matches(rating map[byte]int) bool {
	if !r.conditional {
		return true
	}
	switch r.operand {
	case '>':
		return rating[r.category] > r.value
	case '<':
		return rating[r.category] < r.value
	default:
		return false
	}
}

func (r workflowRule) acceptedRange() ratingRange {
	if r.operand == '<' {
		return ratingRange{start: 1, end: r.value - 1}
	}
	return ratingRange{start: r.value + 1, end: 4000}
}

func (r workflowRule) reversedRange() ratingRange {
	if r.operand == '<' {
		return ratingRange{start: r.value, end: 4000}
	}
	return ratingRange{start: 1, end: r.value}
}

func intersection(a ratingRange, b ratingRange) ratingRange {
	return ratingRange{start: max(a.start, b.start), end: min(a.end, b.end)}
}

func combine(workflows map[string]workflow, entry string, ranges map[byte]ratingRange) int64 {
	switch entry {
	case "R":
		return 0
	case "A":
		var product int64 = 1
		for _, r := range ranges {
			product *= int64(r.end - r.start + 1)
		}
		return product
	}

	newRanges := make(map[byte]ratingRange, len(ranges))
	for category, r := range ranges {
		newRanges[category] = r
	}

	var total int64
	for _, rule := range workflows[entry].rules {
		if !rule.conditional {
			total += combine(workflows, rule.result, newRanges)
			continue
		}

		current := newRanges[rule.category]
		newRange := intersection(current, rule.acceptedRange())
		newReversed := intersection(current, rule.reversedRange())

		newRanges[rule.category] = newRange
		total += combine(workflows, rule.result, newRanges)
		newRanges[rule.category] = newReversed
	}
	return total
}
