package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"image"
	"strings"
)

func main() {
	content := utils.ReadRaw("day3/day3.txt")
	grid := strings.Split(content, "\n")
	rows, cols := len(grid), len(grid[0])
	count := 0
	// i swear to god if the answer is wrong. this loop is already quite unoptimized
	for r := range rows {
		for c := range cols {
			if grid[r][c] == '#' {
				for d:= 1;r+d < rows && c+d < cols;d++ {
					if grid[r][c+d] == '#' && grid[r+d][c] == '#' && grid[r+d][c+d] == '#' {
						count++
					}
				}
			}
		}
	}
	fmt.Println(count)

	// part 2. why is this so hard
	// im using image lib
	mapping := make(map[image.Point]bool)
	points := []image.Point{}
	for r, row := range strings.Fields(content) {
		for c, col := range row {
			if col == '#' {
				point := image.Pt(c, r)
				mapping[point] = true
				points = append(points, point)
			}
		}
	}

	count = 0
	for _, p1 := range points {
		for _, p2 := range points {
			if p1 != p2 {
				dist := p2.Sub(p1)
				rotn := image.Pt(-dist.Y, dist.X)
				if mapping[p1.Add(rotn)] && mapping[p2.Add(rotn)] {
					count++
				}
			}
		}
	}
	fmt.Println(count/4)
}
