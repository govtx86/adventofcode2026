package main

import (
	"bufio"
	"fmt"
	"os"
)

func getInput() (string, error) {
	file, err := os.Open("input.txt")
	if err != nil {
		return "", err
	}
	defer file.Close()

	var inputString string

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	inputString = scanner.Text()

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return inputString, nil
}

var positions = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func nextDistance(current, next int) int {
	if current < next {
		return next - current
	} else {
		return len(positions) - current + next
	}
}

func solvePart1(input string) int {

	distance, current := 0, 1
	for _, c := range input {
		next := positions[c]
		distance += nextDistance(current, next)
		current = next
	}
	return distance
}

func solvePart2(input string) int {
	chars := []rune(input)
	var output []rune
	var count = make(map[rune]int)
	current_position := 0
	current_char := 'r'
	for _, c := range chars {
		count[c]++
	}
	for current_position < len(chars) {
		max := -1
		var max_char rune
		for k, _ := range count {
			if count[k] < 0 {
				continue
			}
			distance := nextDistance(positions[current_char], positions[k])
			if distance > max {
				max = distance
				max_char = k
			}
		}
		for _ = range count[max_char] {
			current_position++
			output = append(output, max_char)
		}
		count[max_char] = -1
		current_char = max_char
	}
	return solvePart1(string(output))
}

func main() {
	input, err := getInput()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Part One: %d\n", solvePart1(input))
	fmt.Printf("Part Two: %d\n", solvePart2(input))
}
