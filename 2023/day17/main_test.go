package main

import (
	"testing"
)

var testHeatMap = []string{
	"2413432311323",
	"3215453535623",
	"3255245654254",
	"3446585845452",
	"4546657867536",
	"1438598798454",
	"4457876987766",
	"3637877979653",
	"4654967986887",
	"4564679986453",
	"1224686865563",
	"2546548887735",
	"4322674655533",
}

func Test_part1(t *testing.T) {
	want := 102

	got := part1(testHeatMap)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}

func Test_part2(t *testing.T) {
	want := 94

	got := part2(testHeatMap)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
