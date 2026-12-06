package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"strings"
)

func main() {
	lines := utils.ReadLines("day4/day4.txt")
	total := 0
	for _, line := range lines {
		b := strings.TrimSpace(line)
		if b == "" {
			continue
		}
		n := len(b)
		for i:=1;i<=n;i++ {
			valid := true
			for j:=0;j<i;j++ {
				var exp byte
				for k := j;k<n;k+=i {
					c := b[k]
					if c == '?' {
						continue
					}
					if exp == 0 {
						exp = c
					} else if c != exp {
						valid = false
						break
					}
				}
				if !valid  {
					break
				}
			}
			if valid {
				total += i
				break
			}
		}
	}
	fmt.Println(total)

	// part 2
	b := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' || r == '\t' {
			return -1
		}
		return r
	}, strings.Join(lines, "\n"))
	n := len(b)
	ans := n
	for i := 1;i<=n;i++ {
		valid := true
		for j:=0;j<i;j++ {
			var exp byte
			for k:=j;k<n;k+=i {
				c := b[k]
				if c == '?' {
					continue
				}
				if exp == 0 {
					exp = c
				} else if c != exp {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
		}
		if valid {
			ans = i
			break
		}
	}
	fmt.Println(ans)
}
