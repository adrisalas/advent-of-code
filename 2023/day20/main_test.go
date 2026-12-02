package main

import (
	"testing"
)

var testModulesSimple = []string{
	"broadcaster -> a, b, c",
	"%a -> b",
	"%b -> c",
	"%c -> inv",
	"&inv -> a",
}

var testModulesComplex = []string{
	"broadcaster -> a",
	"%a -> inv, con",
	"&inv -> b",
	"%b -> con",
	"&con -> output",
}

func Test_part1(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		want := 32000000
		if got := part1(testModulesSimple); got != want {
			t.Errorf("Got %d, want %d", got, want)
		}
	})

	t.Run("complex", func(t *testing.T) {
		want := 11687500
		if got := part1(testModulesComplex); got != want {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
}

func Test_part2(t *testing.T) {
	var want int64 = 1

	got := part2(testModulesComplex)

	if want != got {
		t.Errorf("Got %d, want %d", got, want)
	}
}
