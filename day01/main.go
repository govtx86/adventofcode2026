package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func getInput() ([]int, error) {
	file, err := os.Open("input.txt")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var nums []int

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, err
		}
		nums = append(nums, n)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nums, nil
}

type pair struct {
	num   int
	count int
}

func getNumberFrequencies(input []int) []pair {
	counts := make(map[int]int)
	for _, x := range input {
		counts[x]++
	}
	var pairs []pair
	for num, count := range counts {
		pairs = append(pairs, pair{num, count})
	}
	return pairs
}

func solvePart1(input []int) int {
	pairs := getNumberFrequencies(input)
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})
	product := 1

	for i := range 3 {
		product *= pairs[i].num
	}
	return product
}

func solvePart2(input []int) int {
	pairs := getNumberFrequencies(input)
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count < pairs[j].count
	})
	product := 1

	for i := range 3 {
		product *= pairs[i].num
	}
	return product
}

func main() {
	input, err := getInput()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Part One: %d\n", solvePart1(input))
	fmt.Printf("Part Two: %d\n", solvePart2(input))
}
