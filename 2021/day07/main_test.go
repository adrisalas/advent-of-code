package main

import (
	"testing"
)

var testCrabPositions = readCrabPositions("16,1,2,0,4,2,7,1,2,14")

func Test_part1(t *testing.T) {
	want := 37

	got := part1(testCrabPositions)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 168

	got := part2(testCrabPositions)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
