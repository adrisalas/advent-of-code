package main

import (
	"testing"
)

var testContraption = []string{
	`.|...\....`,
	`|.-.\.....`,
	`.....|-...`,
	`........|.`,
	`..........`,
	`.........\`,
	`..../.\\..`,
	`.-.-/..|..`,
	`.|....-|.\`,
	`..//.|....`,
}

func Test_part1(t *testing.T) {
	want := 46

	got := part1(testContraption)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 51

	got := part2(testContraption)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
