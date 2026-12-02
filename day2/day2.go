package main

import (
	"aoc2026/internal/utils"
	"fmt"
)

func colorIndex(c byte) int {
	switch c {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	}
	return -1
}

func main() {
	content := utils.ReadLines("day2/day2.txt")[0]
	
	mapping := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	curr := 0
	total := 0

	for _, x := range content {
		var dist int
		switch {
			case mapping[x] > curr:
				dist = mapping[x] - curr
			case mapping[x] < curr:
				dist = (mapping[x] - curr)+6
			default:
				dist=6
		}
		total += dist
		curr = mapping[x]
	}
	fmt.Println(total)

	// part 2

	counts := [6]int{}
	for _, x := range content {
		if idx := colorIndex(byte(x)); idx != -1 {
			counts[idx]++
			
		}
	}
	curr = 0
	total = 0
	for range len(content) {
		for dist := 6;dist >= 1;dist-- {
			t := (curr+dist)%6
			if counts[t] > 0 {
				total += dist
				counts[t]--
				curr = t
				break
			}
		}
	}
	fmt.Println(total)
}