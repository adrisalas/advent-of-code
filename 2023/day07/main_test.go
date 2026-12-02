package main

import (
	"testing"
)

var testHands = []string{
	"32T3K 765",
	"T55J5 684",
	"KK677 28",
	"KTJJT 220",
	"QQQJA 483",
}

func Test_part1(t *testing.T) {
	var want int64 = 6440

	got := part1(testHands)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var want int64 = 5905

	got := part2(testHands)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
