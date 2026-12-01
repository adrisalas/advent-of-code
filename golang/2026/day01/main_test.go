package main

import (
	"testing"
)

var input []int = []int{
	57,
	57,
	55,
	57,
	76,
	78,
	57,
	45,
	43,
	78,
	43,
	76,
	43,
	78,
	57,
	45,
	57,
	76,
	43,
	43,
	76,
}

func Test_part1(t *testing.T) {
	want := 186276

	got := part1(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 193050

	got := part2(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
