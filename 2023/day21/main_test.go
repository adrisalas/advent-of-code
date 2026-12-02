package main

import (
	"testing"
)

var testGarden = []string{
	"...........",
	".....###.#.",
	".###.##..#.",
	"..#.#...#..",
	"....#.#....",
	".##..S####.",
	".##..#...#.",
	".......##..",
	".##.#.####.",
	".##..##.##.",
	"...........",
}

func Test_gardenPlotsReached(t *testing.T) {
	want := 16

	got := gardenPlotsReached(testGarden, 6)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
