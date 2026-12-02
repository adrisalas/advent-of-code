package main

import (
	"testing"
)

var testHeightMap = []string{
	"2199943210",
	"3987894921",
	"9856789892",
	"8767896789",
	"9899965678",
}

func Test_part1(t *testing.T) {
	want := 15

	got := part1(testHeightMap)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 1134

	got := part2(testHeightMap)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
