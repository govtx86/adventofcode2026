package main

import "testing"

func TestSolve(t *testing.T) {
	input := []int{
		57, 57, 55, 57, 76, 78, 57,
		45, 43, 78, 43, 76, 43, 78,
		57, 45, 57, 76, 43, 43, 76,
	}

	t.Run("find product of 3 most frequent number", func(t *testing.T) {
		want := 186276
		got := solvePart1(input)

		assertCorrectMessage(t, got, want)
	})

	t.Run("find product of 3 least frequent number", func(t *testing.T) {
		want := 193050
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
