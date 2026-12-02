package main

import (
	"testing"
)

var testGalaxy = []string{
	"...#......",
	".......#..",
	"#.........",
	"..........",
	"......#...",
	".#........",
	".........#",
	"..........",
	".......#..",
	"#...#.....",
}

func Test_part1(t *testing.T) {
	var want int64 = 374

	got := part1(testGalaxy)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var want int64 = 82000210

	got := part2(testGalaxy)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
