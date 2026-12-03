package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	var input string = "vvvvvv"
	want := 0

	got := part1(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	var input string = "vvvvvv"
	want := 0

	got := part1(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
