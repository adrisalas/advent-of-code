package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	input := "3,4,3,1,2"
	var want int64 = 5934

	got := part1(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	input := "3,4,3,1,2"
	var want int64 = 26984457539

	got := part2(input)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
