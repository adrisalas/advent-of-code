package main

import (
	"testing"
)

func Test_part1(t *testing.T) {
	t.Run("roygbv", func(t *testing.T) {
		var input string = "roygbv"
		want := 11

		got := part1(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
	t.Run("vbgyor", func(t *testing.T) {
		var input string = "vbgyor"
		want := 30

		got := part1(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
	t.Run("vvvvvv", func(t *testing.T) {
		var input string = "vvvvvv"
		want := 35

		got := part1(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})

}

func Test_part2(t *testing.T) {
	t.Run("vrvbvg", func(t *testing.T) {
		var input string = "vrvbvg"
		want := 33

		got := part2(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
	t.Run("groovyyoyo", func(t *testing.T) {
		var input string = "groovyyoyo"
		want := 55

		got := part2(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
	t.Run("roygbvroygbvroygbv", func(t *testing.T) {
		var input string = "roygbvroygbvroygbv"
		want := 103

		got := part2(input)

		if want != got {
			t.Errorf("Got %d, want %d", got, want)
		}
	})
}
