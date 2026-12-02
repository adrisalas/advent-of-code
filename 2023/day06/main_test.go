package main

import (
	"testing"
)

var testRaces = []string{
	"Time:      7  15   30",
	"Distance:  9  40  200",
}

func Test_part1(t *testing.T) {
	want := 288

	got := part1(testRaces)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 71503

	got := part2(testRaces)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
