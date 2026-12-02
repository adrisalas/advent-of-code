package main

import (
	"testing"
)

var testMirrors = `#.##..##.
..#.##.#.
##......#
##......#
..#.##.#.
..##..##.
#.#.##.#.

#...##..#
#....#..#
..##..###
#####.##.
#####.##.
..##..###
#....#..#`

func Test_part1(t *testing.T) {
	want := 405

	got := part1(testMirrors)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 400

	got := part2(testMirrors)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
