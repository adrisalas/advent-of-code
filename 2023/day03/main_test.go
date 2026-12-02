package main

import (
	"testing"
)

var testEngine = []string{
	"467..114..",
	"...*......",
	"..35..633.",
	"......#...",
	"617*......",
	".....+.58.",
	"..592.....",
	"......755.",
	"...$.*....",
	".664.598..",
}

func Test_part1(t *testing.T) {
	want := 4361

	got := part1(testEngine)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 467835

	got := part2(testEngine)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
