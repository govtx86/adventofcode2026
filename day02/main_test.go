package main

import "testing"

func TestSolve(t *testing.T) {
	t.Run("solve part one", func(t *testing.T) {
		input := "vbgyor"
		want := 30
		got := solvePart1(input)
		assertCorrectMessage(t, got, want)
	})
	t.Run("solve part two", func(t *testing.T) {
		input := "vrvbvg"
		want := 33
		got := solvePart2(input)
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d want %d", got, want)
	}
}
