package main

import (
	"testing"
)

var testCommands = readCommands([]string{
	"forward 5",
	"down 5",
	"forward 8",
	"up 3",
	"down 8",
	"forward 2",
})

func Test_part1(t *testing.T) {
	want := 150

	got := part1(testCommands)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 900

	got := part2(testCommands)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
