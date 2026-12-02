package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/adrisalas/advent-of-code/utils"
)

type pulse int

const (
	low pulse = iota
	high
)

type module interface {
	getName() string
	getReceivers() []string
	processSignal(signal signal, round int)
}

type signal struct {
	sender         string
	receivers      []string
	pulse          pulse
	dataStructures *dataStructures
}

func (s signal) send(round int) {
	for _, name := range s.receivers {
		if receiver, ok := s.dataStructures.dictionary[name]; ok {
			receiver.processSignal(s, round)
		}
	}
}

type dataStructures struct {
	dictionary map[string]module
	queue      []signal
	usageCount map[string]int
}

type buttonModule struct {
	name      string
	receivers []string
}

func (b *buttonModule) getName() string {
	return b.name
}

func (b *buttonModule) getReceivers() []string {
	return b.receivers
}

func (b *buttonModule) processSignal(s signal, round int) {
	s.dataStructures.queue = append(s.dataStructures.queue, signal{
		sender:         b.name,
		receivers:      b.receivers,
		pulse:          low,
		dataStructures: s.dataStructures,
	})
}

func (b *buttonModule) press(round int, structures *dataStructures) (int, int) {
	b.processSignal(signal{dataStructures: structures}, 0)

	highCount := 0
	lowCount := 0
	for len(structures.queue) > 0 {
		current := structures.queue[0]
		structures.queue = structures.queue[1:]

		current.send(round)
		if current.pulse == high {
			highCount += len(current.receivers)
		} else {
			lowCount += len(current.receivers)
		}
	}
	return highCount, lowCount
}

type broadCaster struct {
	name      string
	receivers []string
}

func (b *broadCaster) getName() string {
	return b.name
}

func (b *broadCaster) getReceivers() []string {
	return b.receivers
}

func (b *broadCaster) processSignal(s signal, round int) {
	s.dataStructures.queue = append(s.dataStructures.queue, signal{
		sender:         b.name,
		receivers:      b.receivers,
		pulse:          s.pulse,
		dataStructures: s.dataStructures,
	})
}

type flipFlop struct {
	name      string
	receivers []string
	on        bool
}

func (f *flipFlop) getName() string {
	return f.name
}

func (f *flipFlop) getReceivers() []string {
	return f.receivers
}

func (f *flipFlop) processSignal(s signal, round int) {
	if s.pulse != low {
		return
	}

	f.on = !f.on
	nextPulse := low
	if f.on {
		nextPulse = high
	}

	s.dataStructures.queue = append(s.dataStructures.queue, signal{
		sender:         f.name,
		receivers:      f.receivers,
		pulse:          nextPulse,
		dataStructures: s.dataStructures,
	})
}

type conjunction struct {
	name           string
	receivers      []string
	previousPulses map[string]pulse
}

func (c *conjunction) getName() string {
	return c.name
}

func (c *conjunction) getReceivers() []string {
	return c.receivers
}

func (c *conjunction) processSignal(s signal, round int) {
	countModulesCallingMe := s.dataStructures.usageCount[c.name]

	c.previousPulses[s.sender] = s.pulse

	allHigh := true
	for _, previousPulse := range c.previousPulses {
		if previousPulse != high {
			allHigh = false
			break
		}
	}

	nextPulse := high
	if allHigh && countModulesCallingMe == len(c.previousPulses) {
		nextPulse = low
	}

	s.dataStructures.queue = append(s.dataStructures.queue, signal{
		sender:         c.name,
		receivers:      c.receivers,
		pulse:          nextPulse,
		dataStructures: s.dataStructures,
	})
}

func main() {
	input := utils.ReadFileToStringSlice(2023, "day20.txt")

	start := time.Now()
	fmt.Printf("Part1: %d\n", part1(input))
	utils.PrintTimeTook(start)
	fmt.Printf("Part2: %d\n", part2(input))
	utils.PrintTimeTook(start)
}

func part1(input []string) int {
	structures := initDataStructures(input)
	startButton := &buttonModule{name: "button", receivers: []string{"broadcaster"}}
	for _, receiver := range startButton.receivers {
		structures.usageCount[receiver]++
	}

	totalHigh := 0
	totalLow := 0
	for round := 1; round <= 1000; round++ {
		highCount, lowCount := startButton.press(round, structures)
		totalHigh += highCount
		totalLow += lowCount
	}
	return totalHigh * totalLow
}

func part2(input []string) int64 {
	structures := initDataStructures(input)

	flipFlops := make(map[string]bool)
	for _, current := range structures.dictionary {
		if _, ok := current.(*flipFlop); ok {
			flipFlops[current.getName()] = true
		}
	}

	broadcaster, ok := structures.dictionary["broadcaster"]
	if !ok {
		return 0
	}

	var results []int64
	for _, name := range broadcaster.getReceivers() {
		start, ok := structures.dictionary[name]
		if !ok {
			continue
		}

		conjunctionName := ""
		for _, receiver := range start.getReceivers() {
			if _, ok := structures.dictionary[receiver].(*conjunction); ok {
				conjunctionName = receiver
				break
			}
		}
		if conjunctionName == "" {
			continue
		}

		results = append(results, binaryCounterResult(structures.dictionary, start, conjunctionName, flipFlops))
	}

	return lcmCollection(results)
}

func binaryCounterResult(dictionary map[string]module, start module, conjunctionName string, flipFlops map[string]bool) int64 {
	current := start
	var result int64

	for index := 0; ; index++ {
		var bit int64
		for _, receiver := range current.getReceivers() {
			if receiver == conjunctionName {
				bit = 1
				break
			}
		}
		result += bit << index

		next := ""
		for _, receiver := range current.getReceivers() {
			if flipFlops[receiver] {
				next = receiver
				break
			}
		}
		if next == "" {
			break
		}
		current = dictionary[next]
	}

	return result
}

func initDataStructures(input []string) *dataStructures {
	structures := &dataStructures{
		dictionary: make(map[string]module),
		usageCount: make(map[string]int),
	}

	for _, line := range input {
		if line == "" {
			continue
		}

		parts := strings.Split(line, " -> ")
		left := parts[0]
		downstream := strings.Split(parts[1], ", ")

		var current module
		switch left[0] {
		case '%':
			current = &flipFlop{name: left[1:], receivers: downstream}
		case '&':
			current = &conjunction{name: left[1:], receivers: downstream, previousPulses: make(map[string]pulse)}
		default:
			current = &broadCaster{name: "broadcaster", receivers: downstream}
		}
		structures.dictionary[current.getName()] = current
	}

	for _, current := range structures.dictionary {
		for _, receiver := range current.getReceivers() {
			structures.usageCount[receiver]++
		}
	}

	return structures
}

func lcmCollection(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}

	result := values[0]
	for _, value := range values[1:] {
		result = (result * value) / gcd(result, value)
	}
	return result
}

func gcd(a int64, b int64) int64 {
	if a != 0 {
		return gcd(b%a, a)
	}
	return b
}
