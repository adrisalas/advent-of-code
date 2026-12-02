package main

import (
	"testing"
)

var testHistory = []string{
	"0 3 6 9 12 15",
	"1 3 6 10 15 21",
	"10 13 16 21 30 45",
}

func Test_part1(t *testing.T) {
	var want int64 = 114

	got := part1(testHistory)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var want int64 = 2

	got := part2(testHistory)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
