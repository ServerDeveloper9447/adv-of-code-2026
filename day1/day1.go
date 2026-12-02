package main

import (
	"aoc2026/internal/utils"
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type Item struct {
	val  int
	freq int
}

func parseInts(lines []string) []int {
	nums := make([]int, 0, len(lines))
	for _, x := range lines {
		if x == "" {
			continue
		}
		i, err := strconv.Atoi(x)
		if err != nil {
			continue
		}
		nums = append(nums, i)
	}
	return nums
}

func kByFrequency(nums []int, k int, least bool) []int {
	if k <= 0 {
		return nil
	}

	counts := make(map[int]int)
	for _, x := range nums {
		counts[x]++
	}

	unique := make([]int, 0, len(counts))
	for x := range counts {
		unique = append(unique, x)
	}

	slices.SortFunc(unique, func(a, b int) int {
		if counts[a] != counts[b] {
			if least {
				return cmp.Compare(counts[a], counts[b])
			}
			return cmp.Compare(counts[b], counts[a])
		}
		return cmp.Compare(a, b)
	})

	if k > len(unique) {
		k = len(unique)
	}
	return unique[:k]
}

func topKFrequent(nums []int, k int) []int {
	return kByFrequency(nums, k, false)
}

func KLeastFrequent(input []string, k int) []int {
	return kByFrequency(parseInts(input), k, true)
}

func main() {
	lines := utils.ReadLines("day1/day1.txt")
	nums := parseInts(lines)

	top3 := topKFrequent(nums, 3)
	if len(top3) == 3 {
		fmt.Printf("%d\n", top3[0]*top3[1]*top3[2])
	}
	// part 2
	least3 := KLeastFrequent(lines, 3)
	if len(least3) == 3 {
		fmt.Printf("%d\n", least3[0]*least3[1]*least3[2])
	}
}
