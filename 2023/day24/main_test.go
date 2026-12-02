package main

import (
	"testing"
)

var testHailstones = []string{
	"19, 13, 30 @ -2,  1, -2",
	"18, 19, 22 @ -1, -1, -2",
	"20, 25, 34 @ -2, -2, -4",
	"12, 31, 28 @ -1, -2, -1",
	"20, 19, 15 @  1, -5, -3",
}

func Test_part1(t *testing.T) {
	want := 2

	got := countIntersections(getHailstones(testHailstones), 7, 27)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var want int64 = 47

	got := part2(testHailstones)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
