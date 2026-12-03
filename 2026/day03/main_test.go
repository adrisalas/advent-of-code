package main

import (
	"strings"
	"testing"
)

func Test_part1(t *testing.T) {
	input := [][]rune{
		[]rune("#.#.#"),
		[]rune("....."),
		[]rune("#.#.#"),
		[]rune("....."),
		[]rune("#.#.#"),
	}
	want := 5

	got := part1(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	tests := []struct {
		name string
		grid string
		want int
	}{
		{"axis-aligned", `#...#
.....
.....
.....
#...#`, 1},
		{"diagonal", `.#...
....#
.....
#....
...#.`, 1},
		{"diamond", `..#..
.....
#...#
.....
..#..`, 1},
		{"large-rotated", `....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"six-axis-aligned", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"six-rotated", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := strings.Split(tt.grid, "\n")
			input := make([][]rune, len(lines))
			for i, line := range lines {
				input[i] = []rune(line)
			}

			if got := part2(input); got != tt.want {
				t.Errorf("part2() = %d, want %d", got, tt.want)
			}
		})
	}
}
