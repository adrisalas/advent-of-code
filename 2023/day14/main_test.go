package main

import (
	"testing"
)

var testRocks = []string{
	"O....#....",
	"O.OO#....#",
	".....##...",
	"OO.#O....O",
	".O.....O#.",
	"O.#..O.#.#",
	"..O..#O..O",
	".......O..",
	"#....###..",
	"#OO..#....",
}

func Test_part1(t *testing.T) {
	want := 136

	got := part1(testRocks)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 64

	got := part2(testRocks)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
